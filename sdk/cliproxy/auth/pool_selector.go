package auth

import (
	"context"
	"math"
	"strings"
	"sync"
	"time"

	cliproxyexecutor "github.com/router-for-me/CLIProxyAPI/v8/sdk/cliproxy/executor"
)

type QuotaWindow struct {
	Used     float64
	Reset    *time.Time
	Duration time.Duration
	Name     string
	Label    string
}

type ResetCredit struct {
	ID        string    `json:"id"`
	ExpiresAt time.Time `json:"expires_at"`
	Label     string    `json:"label,omitempty"`
}

type QuotaSnapshot struct {
	Plan      string
	Short     *QuotaWindow
	Long      []QuotaWindow
	CheckedAt time.Time
	// DisplayWindows contains readings for the dashboard outside quota-based routing.
	DisplayWindows []QuotaWindow
	// Credits counts banked resets. CreditExpiry is when the soonest one expires.
	Credits      int
	CreditExpiry *time.Time
	ResetCredits []ResetCredit
	// PlanEndsAt is set only for a subscription that will not renew.
	PlanEndsAt *time.Time
}

// CreditRedeemWindow is how long before a banked reset expires maintenance redeems it.
const CreditRedeemWindow = 5 * time.Minute

// QuotaStore shares authoritative observations between account maintenance and selection.
// No selector performs network or filesystem work.
type QuotaStore struct {
	mu       sync.RWMutex
	accounts map[string]QuotaSnapshot
}

func NewQuotaStore() *QuotaStore { return &QuotaStore{accounts: make(map[string]QuotaSnapshot)} }

func (s *QuotaStore) Set(id string, snapshot QuotaSnapshot) {
	if s == nil {
		return
	}
	snapshot.Long = append([]QuotaWindow(nil), snapshot.Long...)
	snapshot.DisplayWindows = append([]QuotaWindow(nil), snapshot.DisplayWindows...)
	snapshot.ResetCredits = append([]ResetCredit(nil), snapshot.ResetCredits...)
	s.mu.Lock()
	if s.accounts == nil {
		s.accounts = make(map[string]QuotaSnapshot)
	}
	s.accounts[id] = snapshot
	s.mu.Unlock()
}

// SetUsage stores a usage reading and keeps the banked resets already recorded, in one step, so a
// concurrent credit listing is never overwritten with older credits.
func (s *QuotaStore) SetUsage(id string, snapshot QuotaSnapshot) {
	if s == nil {
		return
	}
	snapshot.Long = append([]QuotaWindow(nil), snapshot.Long...)
	snapshot.DisplayWindows = append([]QuotaWindow(nil), snapshot.DisplayWindows...)
	s.mu.Lock()
	if s.accounts == nil {
		s.accounts = make(map[string]QuotaSnapshot)
	}
	previous := s.accounts[id]
	snapshot.Credits, snapshot.CreditExpiry, snapshot.ResetCredits = previous.Credits, previous.CreditExpiry, previous.ResetCredits
	s.accounts[id] = snapshot
	s.mu.Unlock()
}

func (s *QuotaStore) Get(id string) (QuotaSnapshot, bool) {
	if s == nil {
		return QuotaSnapshot{}, false
	}
	s.mu.RLock()
	snapshot, ok := s.accounts[id]
	s.mu.RUnlock()
	snapshot.Long = append([]QuotaWindow(nil), snapshot.Long...)
	snapshot.DisplayWindows = append([]QuotaWindow(nil), snapshot.DisplayWindows...)
	snapshot.ResetCredits = append([]ResetCredit(nil), snapshot.ResetCredits...)
	return snapshot, ok
}

// Pressure scores budget left against its loss deadline, normalized by window duration.
// Short windows gate availability and are scored only when no budget window applies.
func (s *QuotaStore) Pressure(id, model string, now time.Time) (score float64, exhausted, fresh bool) {
	snapshot, ok := s.Get(id)
	if !ok || now.Sub(snapshot.CheckedAt) > 10*time.Minute || snapshot.CheckedAt.Sub(now) > time.Minute {
		return 0, false, false
	}
	windows := applicableQuotaWindows(snapshot, model)
	if len(windows) == 0 {
		return 0, false, false
	}
	for _, window := range windows {
		if math.IsNaN(window.Used) || math.IsInf(window.Used, 0) || window.Used < 0 || window.Duration <= 0 {
			return 0, false, false
		}
		if window.Used >= 100 && (window.Reset == nil || window.Reset.After(now)) {
			return 0, true, true
		}
	}
	// Maintenance redeems banked resets in their last five minutes.
	var credit *time.Time
	if snapshot.CreditExpiry != nil && snapshot.CreditExpiry.After(now) {
		redeemAt := snapshot.CreditExpiry.Add(-CreditRedeemWindow)
		credit = &redeemAt
	}
	// applicableQuotaWindows appends Short last, after all applicable budget windows.
	if snapshot.Short != nil && len(windows) > 1 {
		windows = windows[:len(windows)-1]
	}
	for _, window := range windows {
		if window.Reset != nil && !window.Reset.IsZero() && !window.Reset.After(now) {
			return 0, false, false
		}
		// Redeeming a banked reset refills the account, so quota left when it expires is lost.
		deadline := window.Reset
		if deadline != nil && deadline.IsZero() {
			deadline = nil
		}
		if credit != nil && (deadline == nil || credit.Before(*deadline)) {
			deadline = credit
		}
		if end := snapshot.PlanEndsAt; end != nil && !end.IsZero() && (deadline == nil || end.Before(*deadline)) {
			deadline = end
		}
		if deadline == nil {
			if window.Used > 0 {
				return 0, false, false
			}
			continue
		}
		// Overlapping budgets, including model-specific weeks, share the remaining quota.
		left := 1 - window.Used/100
		for _, longer := range windows {
			if longer.Duration >= window.Duration {
				left = math.Min(left, 1-longer.Used/100)
			}
		}
		pressure := left * window.Duration.Seconds() / math.Max(deadline.Sub(now).Seconds(), 300)
		score = math.Max(score, pressure)
	}
	return score, false, true
}

func applicableQuotaWindows(snapshot QuotaSnapshot, model string) []QuotaWindow {
	model = strings.ToLower(model)
	windows := make([]QuotaWindow, 0, len(snapshot.Long)+1)
	for _, window := range snapshot.Long {
		if window.Name != "" && window.Name != "seven_day" {
			family := strings.TrimPrefix(window.Name, "seven_day_")
			if family == "" || !strings.Contains(model, family) {
				continue
			}
		}
		windows = append(windows, window)
	}
	if snapshot.Short != nil {
		windows = append(windows, *snapshot.Short)
	}
	return windows
}

// QuotaPressureSelector applies only when native session affinity needs a new seat.
// Keep it outside the scheduler fast path, which understands built-in ordering only.
type QuotaPressureSelector struct {
	Quotas   *QuotaStore
	Fallback Selector
}

func (s *SessionAffinitySelector) availableFallbackAuths(ctx context.Context, auths []*Auth, provider, model string, now time.Time) ([]*Auth, error) {
	if _, ok := s.fallback.(*QuotaPressureSelector); ok {
		return getSelectorAvailableAuthsAcrossPriorities(ctx, auths, provider, model, now)
	}
	return getSelectorAvailableAuths(ctx, auths, provider, model, now)
}

func (s *SessionAffinitySelector) fallbackPriorityAuths(auths []*Auth) []*Auth {
	if _, ok := s.fallback.(*QuotaPressureSelector); ok {
		return auths
	}
	return highestPriorityAuths(auths)
}

func (s *QuotaPressureSelector) Pick(ctx context.Context, provider, model string, opts cliproxyexecutor.Options, auths []*Auth) (*Auth, error) {
	now := time.Now()
	available, err := getSelectorAvailableAuthsAcrossPriorities(ctx, auths, provider, model, now)
	if err != nil {
		return nil, err
	}
	// Filter authoritative quota before choosing a priority tier. An exhausted
	// high-priority account must not hide an eligible lower-priority account.
	eligible := make([]*Auth, 0, len(available))
	for _, account := range available {
		_, full, _ := s.Quotas.Pressure(account.ID, model, now)
		if !full {
			eligible = append(eligible, account)
		}
	}
	if len(eligible) > 0 {
		available = preferCodexWebsocketAuths(ctx, provider, highestPriorityAuths(eligible))
	}
	var candidates []*Auth
	best := -1.0
	unknown := make([]*Auth, 0, len(available))
	var next time.Time
	for _, account := range available {
		score, full, fresh := s.Quotas.Pressure(account.ID, model, now)
		if full {
			var accountReady time.Time
			unknownReset := false
			if snapshot, ok := s.Quotas.Get(account.ID); ok {
				for _, window := range applicableQuotaWindows(snapshot, model) {
					if window.Used < 100 || (window.Reset != nil && !window.Reset.After(now)) {
						continue
					}
					if window.Reset == nil {
						unknownReset = true
						continue
					}
					if window.Reset.After(accountReady) {
						accountReady = *window.Reset
					}
				}
			}
			if unknownReset {
				accountReady = now.Add(5 * time.Minute)
			}
			if !accountReady.IsZero() && (next.IsZero() || accountReady.Before(next)) {
				next = accountReady
			}
			continue
		}
		if !fresh {
			unknown = append(unknown, account)
			continue
		}
		if score > best {
			best = score
			candidates = []*Auth{account}
		} else if score == best {
			candidates = append(candidates, account)
		}
	}
	if len(candidates) == 0 {
		candidates = unknown
	}
	if len(candidates) == 0 {
		if next.IsZero() {
			next = now.Add(5 * time.Minute)
		}
		return nil, NewModelCooldownError(model, provider, next.Sub(now))
	}
	return s.Fallback.Pick(ctx, provider, model, opts, candidates)
}

// markQuotaPressureUsageLimit reports a quota-pressure cooldown as a usage limit when every
// candidate is out of quota by polled windows or a credential_quota cooldown. The selector only
// sees available credentials, so the caller passes every candidate to keep a credential that
// is held back by a transient rate limit from turning the cooldown into a usage limit.
func markQuotaPressureUsageLimit(selector Selector, err error, candidates []*Auth, model string, now time.Time) error {
	if affinity, ok := selector.(*SessionAffinitySelector); ok && affinity != nil {
		selector = affinity.fallback
	}
	quotaPressure, ok := selector.(*QuotaPressureSelector)
	cooldown, okCooldown := err.(*modelCooldownError)
	if !ok || quotaPressure == nil || !okCooldown || cooldown == nil || cooldown.usageLimit || len(candidates) == 0 {
		return err
	}
	for _, candidate := range candidates {
		if candidate == nil {
			return err
		}
		if _, full, _ := quotaPressure.Quotas.Pressure(candidate.ID, model, now); !full && !allCredentialQuotaActive([]*Auth{candidate}, now) {
			return err
		}
	}
	marked := *cooldown
	marked.usageLimit = true
	return &marked
}
