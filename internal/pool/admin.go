package pool

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/router-for-me/CLIProxyAPI/v8/internal/thinking"
	coreauth "github.com/router-for-me/CLIProxyAPI/v8/sdk/cliproxy/auth"
)

// authorizeOwner reuses the management key check, including its failed-attempt bans.
func (p *Pool) authorizeOwner(w http.ResponseWriter, r *http.Request) bool {
	allowed, status, message := p.oauth.AuthenticateManagementKey(clientIP(r), false, bearer(r, false))
	if !allowed {
		jsonReply(w, status, map[string]string{"error": message})
	}
	return allowed
}

// authorizeHidden admits the owner like authorizeOwner and answers anyone else as if the path did not exist.
func (p *Pool) authorizeHidden(w http.ResponseWriter, r *http.Request) bool {
	allowed, _, _ := p.oauth.AuthenticateManagementKey(clientIP(r), false, bearer(r, false))
	if !allowed {
		jsonReply(w, 404, map[string]string{"error": "Not found"})
	}
	return allowed
}

type adminMember struct {
	Name               string           `json:"name"`
	Requests           int64            `json:"requests"`
	Total              int64            `json:"total"`
	TodayRequests      int64            `json:"today_requests"`
	TodayTotal         int64            `json:"today_total"`
	LastUsed           int64            `json:"last_used,omitempty"`
	LastUsedByProvider map[string]int64 `json:"last_used_by_provider,omitempty"`
	Managed            bool             `json:"managed"`
	Paused             bool             `json:"paused,omitempty"`
	// ID is the usage ID, shown to the owner to open the member's prompts.
	ID string `json:"id,omitempty"`
	// Days holds each provider's tokens per usage day, from the pool's first usage day to today.
	Days map[string][]int64 `json:"days"`
}

type adminWindow struct {
	Name  string     `json:"name"`
	Label string     `json:"label,omitempty"`
	Used  float64    `json:"used"`
	Reset *time.Time `json:"reset,omitempty"`
}

type adminAccount struct {
	ID           string                 `json:"id"`
	Provider     string                 `json:"provider"`
	Plan         string                 `json:"plan,omitempty"`
	Email        string                 `json:"email,omitempty"`
	Name         string                 `json:"name,omitempty"`
	State        string                 `json:"state"`
	Next         bool                   `json:"next"`
	Score        *float64               `json:"score,omitempty"`
	Windows      []adminWindow          `json:"windows"`
	CheckedAt    *time.Time             `json:"checked_at,omitempty"`
	LastUsed     int64                  `json:"last_used,omitempty"`
	LastMembers  []string               `json:"last_members,omitempty"`
	ResetCredits []coreauth.ResetCredit `json:"reset_credits,omitempty"`
	Renews       *time.Time             `json:"renews,omitempty"`
	Ends         bool                   `json:"ends,omitempty"`
	// Members estimates how much of the current weekly limit each member used, in percent,
	// by splitting it by their tokens on the account since the window began.
	Members map[string]float64 `json:"members,omitempty"`
}

func (p *Pool) memberName(names map[string]string, client string) string {
	if name, ok := names[client]; ok {
		return name
	}
	return "Key " + client[:6]
}

// statusData lists accounts in routing order with their limits and recent use, and every
// member's usage.
func (p *Pool) statusData(role string) (any, error) {
	ctx := context.Background()
	clients, err := p.clients.Snapshot()
	if err != nil {
		return nil, err
	}
	names, err := p.clientNames(ctx)
	if err != nil {
		return nil, err
	}
	active := make(map[string]bool, len(clients))
	paused := make(map[string]bool, len(clients))
	for name, client := range clients {
		id := client.usageID()
		names[id], active[id], paused[id] = name, true, client.Paused
	}
	today := usageDay(time.Now())
	members := make(map[string]*adminMember)
	member := func(client string) *adminMember {
		if members[client] == nil {
			members[client] = &adminMember{Name: p.memberName(names, client), Managed: active[client], Paused: paused[client]}
		}
		return members[client]
	}
	for client := range active {
		member(client)
	}
	type dayUsage struct {
		client, day, provider string
		requests, total       int64
	}
	var days []dayUsage
	first := ""
	err = eachRow(ctx, p.db, `SELECT client, day, provider, SUM(requests), SUM(total) FROM pool_usage GROUP BY 1, 2, 3`, func(rows *sql.Rows) error {
		var item dayUsage
		if errScan := rows.Scan(&item.client, &item.day, &item.provider, &item.requests, &item.total); errScan != nil {
			return errScan
		}
		if first == "" || item.day < first {
			first = item.day
		}
		days = append(days, item)
		member(item.client)
		return nil
	})
	if err != nil {
		return nil, err
	}
	start, _ := time.Parse("2006-01-02", today)
	length := 1
	if parsed, errDay := time.Parse("2006-01-02", first); errDay == nil && parsed.Before(start) {
		length += int(start.Sub(parsed).Hours() / 24)
	}
	// Members first seen below have no usage history.
	for _, item := range members {
		item.Days = map[string][]int64{"claude": make([]int64, length), "codex": make([]int64, length), "antigravity": make([]int64, length)}
	}
	for _, item := range days {
		target := members[item.client]
		target.Requests += item.requests
		target.Total += item.total
		if item.day == today {
			target.TodayRequests += item.requests
			target.TodayTotal += item.total
		}
		if parsed, errDay := time.Parse("2006-01-02", item.day); errDay == nil {
			if index := length - 1 - int(start.Sub(parsed).Hours()/24); index >= 0 && index < length {
				if values := target.Days[dashboardProvider(item.provider)]; values != nil {
					values[index] += item.total
				}
			}
		}
	}

	lastUsed := map[string]int64{}
	memberLast := map[string]map[string]int64{}
	err = eachRow(ctx, p.db, `SELECT account, client, MAX(last_used) FROM account_usage GROUP BY 1, 2`, func(rows *sql.Rows) error {
		var account, client string
		var last int64
		if errScan := rows.Scan(&account, &client, &last); errScan != nil {
			return errScan
		}
		lastUsed[account] = max(lastUsed[account], last)
		if memberLast[account] == nil {
			memberLast[account] = map[string]int64{}
		}
		name := p.memberName(names, client)
		memberLast[account][name] = max(memberLast[account][name], last)
		target := member(client)
		target.LastUsed = max(target.LastUsed, last)
		return nil
	})
	if err != nil {
		return nil, err
	}
	err = eachRow(ctx, p.db, `SELECT client,provider,last_used FROM provider_usage`, func(rows *sql.Rows) error {
		var client, provider string
		var last int64
		if errScan := rows.Scan(&client, &provider, &last); errScan != nil {
			return errScan
		}
		target := member(client)
		if target.LastUsedByProvider == nil {
			target.LastUsedByProvider = map[string]int64{}
		}
		provider = dashboardProvider(provider)
		target.LastUsedByProvider[provider] = max(target.LastUsedByProvider[provider], last)
		target.LastUsed = max(target.LastUsed, last)
		return nil
	})
	if err != nil {
		return nil, err
	}

	memberList := make([]*adminMember, 0, len(members))
	for client, item := range members {
		if role == "owner" {
			item.ID = client
		}
		memberList = append(memberList, item)
	}
	sort.Slice(memberList, func(i, j int) bool { return memberList[i].Name < memberList[j].Name })
	accountNames := map[string]string{}
	err = eachRow(ctx, p.db, `SELECT account,name FROM account_names`, func(rows *sql.Rows) error {
		var id, name string
		errScan := rows.Scan(&id, &name)
		accountNames[id] = name
		return errScan
	})
	if err != nil {
		return nil, err
	}

	models, err := p.models(ctx)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	accountList := make([]*adminAccount, 0)
	for _, state := range p.accountStates(now) {
		auth := state.auth
		item := &adminAccount{ID: auth.EnsureIndex(), Provider: auth.Provider, State: state.state, Next: state.next, Score: state.score, Windows: []adminWindow{}, LastUsed: lastUsed[auth.ID], LastMembers: recentMembers(memberLast[auth.ID], now)}
		if role == "owner" {
			item.Email, _ = auth.Metadata["email"].(string)
		}
		item.Name = accountNames[auth.ID]
		item.Renews, item.Ends = p.maintenance.Renewal(auth, now)
		if snapshot, ok := p.quotas.Get(auth.ID); ok {
			item.Plan = snapshot.Plan
			checked := snapshot.CheckedAt
			item.CheckedAt = &checked
			item.ResetCredits = snapshot.ResetCredits
			memberShares := func(window coreauth.QuotaWindow) (map[string]float64, error) {
				if window.Reset == nil || window.Used <= 0 {
					return nil, nil
				}
				length := window.Duration
				if length <= 0 {
					length = 7 * 24 * time.Hour
				}
				tokens := map[string]int64{}
				var sum int64
				errShares := eachRow(ctx, p.db, `SELECT client, SUM(total) FROM account_usage WHERE day >= ? AND account = ? GROUP BY client`, func(rows *sql.Rows) error {
					var client string
					var total int64
					errScan := rows.Scan(&client, &total)
					tokens[client] += total
					sum += total
					return errScan
				}, usageDay(window.Reset.Add(-length)), auth.ID)
				if errShares != nil || sum <= 0 {
					return nil, errShares
				}
				shares := map[string]float64{}
				for client, total := range tokens {
					shares[p.memberName(names, client)] += window.Used * float64(total) / float64(sum)
				}
				return shares, nil
			}
			if len(snapshot.DisplayWindows) > 0 {
				enabled := p.enabledAntigravityModels(auth, models)
				var primaryWeekly *coreauth.QuotaWindow
				for i := range snapshot.DisplayWindows {
					window := snapshot.DisplayWindows[i]
					if antigravityWindowShown(window.Name, enabled) {
						item.Windows = append(item.Windows, adminWindow{Name: window.Name, Label: antigravityWindowLabel(window, enabled), Used: window.Used, Reset: window.Reset})
						if window.Name == "gemini-weekly" || (primaryWeekly == nil && strings.HasSuffix(window.Name, "-weekly")) {
							w := window
							primaryWeekly = &w
						}
					}
				}
				if primaryWeekly != nil {
					if item.Members, err = memberShares(*primaryWeekly); err != nil {
						return nil, err
					}
				}
			}
			if snapshot.Short != nil {
				item.Windows = append(item.Windows, adminWindow{Name: "five_hour", Used: snapshot.Short.Used, Reset: snapshot.Short.Reset})
			}
			for _, window := range snapshot.Long {
				name := window.Name
				if name == "" {
					name = "seven_day"
				}
				if name == "seven_day" {
					if item.Members, err = memberShares(window); err != nil {
						return nil, err
					}
				}
				if modelWindowShown(models, auth.Provider, name) {
					item.Windows = append(item.Windows, adminWindow{Name: name, Used: window.Used, Reset: window.Reset})
				}
			}
		}
		accountList = append(accountList, item)
	}
	data := map[string]any{"role": role, "members": memberList, "accounts": accountList, "today": today}
	data["fable_enabled"] = modelWindowShown(models, "claude", "seven_day_fable")
	if role == "owner" {
		options, err := p.poolOptions(ctx)
		if err != nil {
			return nil, err
		}
		data["models"] = models
		data["options"] = adminOptionList(options, models)
	}
	data["server_time"] = time.Now().UnixMilli()
	return data, nil
}

func (p *Pool) enabledAntigravityModels(auth *coreauth.Auth, models []adminModel) []string {
	var enabled []string
	for _, model := range models {
		if model.Enabled && model.Provider == "antigravity" {
			upstream := p.manager.ResolveExecutionModel(auth, model.ID)
			enabled = append(enabled, strings.ToLower(thinking.ParseSuffix(upstream).ModelName))
		}
	}
	return enabled
}

func antigravityWindowLabel(window coreauth.QuotaWindow, models []string) string {
	if window.Name != "3p-weekly" {
		return window.Label
	}
	hasClaude := slices.ContainsFunc(models, func(m string) bool { return strings.HasPrefix(m, "claude-") })
	hasGPT := slices.ContainsFunc(models, func(m string) bool { return strings.HasPrefix(m, "gpt-") })
	switch {
	case hasClaude && !hasGPT:
		return "Claude weekly"
	case hasGPT && !hasClaude:
		return "GPT weekly"
	default:
		return "Claude & GPT weekly"
	}
}

func antigravityWindowShown(window string, models []string) bool {
	return slices.ContainsFunc(models, func(model string) bool {
		switch window {
		case "gemini-weekly", "gemini-5h":
			return strings.HasPrefix(model, "gemini-")
		case "3p-weekly":
			return strings.HasPrefix(model, "claude-") || strings.HasPrefix(model, "gpt-")
		default:
			return window == model
		}
	})
}

// A model's own weekly limit, such as seven_day_fable, only matters while that model can be picked.
func modelWindowShown(models []adminModel, provider, name string) bool {
	family, ok := strings.CutPrefix(name, "seven_day_")
	return !ok || slices.ContainsFunc(models, func(model adminModel) bool {
		return model.Enabled && model.Provider == provider && strings.Contains(strings.ToLower(model.ID), family)
	})
}

type accountState struct {
	auth  *coreauth.Auth
	state string
	next  bool
	score *float64
	// back is when an account that can't take requests is expected to recover.
	back time.Time
}

// accountStates lists pooled accounts in routing order and marks each provider's next pick.
func (p *Pool) accountStates(now time.Time) []*accountState {
	states := make([]*accountState, 0)
	best := map[string]*accountState{}
	for _, auth := range p.manager.List() {
		if !pooledAccount(auth) {
			continue
		}
		item := &accountState{auth: auth, state: "unknown quota"}
		// Model-specific weekly limits can change the choice for that model.
		score, exhausted, fresh := p.quotas.Pressure(auth.ID, "", now)
		snapshot, _ := p.quotas.Get(auth.ID)
		// Blocked accounts are exhausted only when their week is spent. Otherwise they wait on a shorter limit.
		blocked := "cooling down"
		if weekSpent(snapshot, now) {
			blocked = "exhausted"
		}
		switch {
		case auth.Disabled:
			item.state = "disabled"
		// An account whose refresh token was rejected keeps its last limits but serves nothing until it is signed in again.
		case needsSignIn(auth, now):
			item.state = "needs sign-in"
		case auth.Unavailable && auth.NextRetryAfter.After(now):
			item.state, item.back = blocked, auth.NextRetryAfter
		case exhausted:
			item.state, item.back = blocked, exhaustedUntil(snapshot)
		case fresh:
			item.state, item.score = "available", &score
			if best[auth.Provider] == nil || score > *best[auth.Provider].score || (score == *best[auth.Provider].score && auth.ID < best[auth.Provider].auth.ID) {
				best[auth.Provider] = item
			}
		case auth.Provider == "antigravity":
			item.state = "available"
		}
		states = append(states, item)
	}
	for _, item := range best {
		item.next = true
	}
	sort.Slice(states, func(i, j int) bool {
		a, b := states[i], states[j]
		if a.auth.Provider != b.auth.Provider {
			return a.auth.Provider < b.auth.Provider
		}
		if (a.score == nil) != (b.score == nil) {
			return a.score != nil
		}
		if a.score != nil && *a.score != *b.score {
			return *a.score > *b.score
		}
		// Accounts that can't take requests follow, the soonest to recover first.
		if rank := map[string]int{"unknown quota": 0, "cooling down": 1, "exhausted": 2, "needs sign-in": 3, "disabled": 4}; rank[a.state] != rank[b.state] {
			return rank[a.state] < rank[b.state]
		}
		if !a.back.Equal(b.back) {
			return a.back.Before(b.back)
		}
		return a.auth.ID < b.auth.ID
	})
	return states
}

// weekSpent reports whether the weekly window that applies to every model is used up.
func weekSpent(snapshot coreauth.QuotaSnapshot, now time.Time) bool {
	for _, window := range snapshot.Long {
		if (window.Name == "" || window.Name == "seven_day") && window.Used >= 100 && (window.Reset == nil || window.Reset.After(now)) {
			return true
		}
	}
	return false
}

// exhaustedUntil is when the last full window that applies to every model resets.
func exhaustedUntil(snapshot coreauth.QuotaSnapshot) (until time.Time) {
	full := func(window coreauth.QuotaWindow) {
		if window.Used >= 100 && window.Reset != nil && window.Reset.After(until) {
			until = *window.Reset
		}
	}
	for _, window := range snapshot.Long {
		if window.Name == "" || window.Name == "seven_day" {
			full(window)
		}
	}
	if snapshot.Short != nil {
		full(*snapshot.Short)
	}
	return until
}

func (p *Pool) adminClients(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Action  string `json:"action"`
		Name    string `json:"name"`
		NewName string `json:"new_name"`
	}
	if !decodeBody(w, r, &body) {
		return
	}
	if body.Action == "show" {
		clients, err := p.clients.Snapshot()
		client, exists := clients[body.Name]
		if err != nil || !exists {
			jsonReply(w, 400, map[string]string{"error": "unknown client"})
			return
		}
		jsonReply(w, 200, map[string]string{"inference": client.Inference, "prompt": setupPrompt(p.cfg.Origin, client)})
		return
	}
	var created Client
	err := p.clients.Update(func(clients map[string]Client) error {
		switch body.Action {
		case "add":
			var err error
			created, err = AddClient(clients, body.Name)
			return err
		case "rotate":
			var err error
			created, err = RotateClient(clients, body.Name)
			return err
		case "rename":
			return RenameClient(clients, body.Name, body.NewName)
		case "revoke":
			return RevokeClient(clients, body.Name)
		case "pause", "resume":
			return PauseClient(clients, body.Name, body.Action == "pause")
		}
		return fmt.Errorf("unknown action")
	})
	if err != nil {
		jsonReply(w, 400, map[string]string{"error": err.Error()})
		return
	}
	if body.Action == "rotate" {
		jsonReply(w, 200, map[string]string{"prompt": setupPrompt(p.cfg.Origin, created)})
		return
	}
	if errSync := p.syncUsage(); errSync != nil {
		jsonReply(w, 500, map[string]string{"error": "Saved, but usage names could not be updated"})
		return
	}
	if body.Action != "add" {
		jsonReply(w, 200, map[string]string{})
		return
	}
	jsonReply(w, 200, map[string]string{"prompt": setupPrompt(p.cfg.Origin, created)})
}

// setupPrompt fits in one Discord message. The proxy enforces effort and fast-mode limits itself.
func setupPrompt(origin string, client Client) string {
	// Fenced so it copies cleanly from Discord.
	return fmt.Sprintf("```\n"+`Set up Claude Code, Codex and Antigravity through my friend's shared AI proxy. Preserve unrelated settings and chat history. Never print or commit the key.

URL: %[1]s
Key: %[2]s

1. Install missing CLIs. If Nix or another tool manages ~/.claude/settings.json or ~/.codex/config.toml, edit its source.
2. Claude Code: in settings.json "env", set ANTHROPIC_BASE_URL to the URL and ANTHROPIC_AUTH_TOKEN to the key, and top-level "promptCacheTtl": "1h". Remove conflicting ANTHROPIC_API_KEY, apiKeyHelper and proxy overrides, checking shell profiles too.
3. Codex: set top-level model_provider = "cliproxy" in config.toml and replace [model_providers.cliproxy] with:
[model_providers.cliproxy]
name = "CLIProxyAPI"
base_url = "%[1]s/v1"
model_catalog_url = "%[1]s/v1/models?provider=codex"
wire_api = "responses"
requires_openai_auth = false
supports_websockets = true
experimental_bearer_token = "%[2]s"
4. Antigravity: use Gemini CLI with GOOGLE_GEMINI_BASE_URL set to the URL and GEMINI_API_KEY set to the proxy key. Pick a Gemini model from /v1/models?provider=antigravity using Bearer auth.
5. T3 Code: verify official pingdotgg/t3code works. Repair or replace broken installs, preserving data. Install or update the CLI with irm https://t3.codes/install.ps1 | iex on Windows or curl -fsSL https://t3.codes/install.sh | sh on Linux/macOS. Stop any desktop server sharing its data. Run t3 connect, help me sign in, verify autostart (sign-in on Windows/macOS, boot on Linux) and check the connection at https://app.t3.codes. Use Claude Code for Claude and Codex ("Use existing CLI") for OpenAI. Hide models absent from the proxy catalog.
6. Check /v1/models using Bearer auth and send a short request through each CLI with a listed model. Report changes, results and any quota or auth errors. End with %[1]s/proxy.
`+"```", origin, client.Inference)
}

// recentMembers lists who used an account in the last ten minutes, most recent first, or
// whoever used it last when nobody has since.
func recentMembers(last map[string]int64, now time.Time) []string {
	names := make([]string, 0, len(last))
	for name := range last {
		names = append(names, name)
	}
	sort.Slice(names, func(i, j int) bool { return last[names[i]] > last[names[j]] })
	cutoff := now.Add(-10 * time.Minute).Unix()
	for i, name := range names {
		if last[name] < cutoff {
			return names[:max(i, 1)]
		}
	}
	return names
}
