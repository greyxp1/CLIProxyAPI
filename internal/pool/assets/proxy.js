const $ = selector => document.querySelector(selector)
const names = { claude: 'Claude', codex: 'Codex', antigravity: 'Gemini' }
// T3 Code's provider marks, so both apps look the same.
const icons = {
  antigravity: '<svg viewBox="0 0 128 128" fill="none" aria-hidden="true"><image href="/proxy/antigravity.png" width="128" height="128"/></svg>',
  claude: '<svg viewBox="0 0 256 257" fill="#d97757" aria-hidden="true"><path d="m50.228 170.321 50.357-28.257.843-2.463-.843-1.361h-2.462l-8.426-.518-28.775-.778-24.952-1.037-24.175-1.296-6.092-1.297L0 125.796l.583-3.759 5.12-3.434 7.324.648 16.202 1.101 24.304 1.685 17.629 1.037 26.118 2.722h4.148l.583-1.685-1.426-1.037-1.101-1.037-25.147-17.045-27.22-18.017-14.258-10.37-7.713-5.25-3.888-4.925-1.685-10.758 7-7.713 9.397.649 2.398.648 9.527 7.323 20.35 15.75L94.817 91.9l3.889 3.24 1.555-1.102.195-.777-1.75-2.917-14.453-26.118-15.425-26.572-6.87-11.018-1.814-6.61c-.648-2.723-1.102-4.991-1.102-7.778l7.972-10.823L71.42 0 82.05 1.426l4.472 3.888 6.61 15.101 10.694 23.786 16.591 32.34 4.861 9.592 2.592 8.879.973 2.722h1.685v-1.556l1.36-18.211 2.528-22.36 2.463-28.776.843-8.1 4.018-9.722 7.971-5.25 6.222 2.981 5.12 7.324-.713 4.73-3.046 19.768-5.962 30.98-3.889 20.739h2.268l2.593-2.593 10.499-13.934 17.628-22.036 7.778-8.749 9.073-9.657 5.833-4.601h11.018l8.1 12.055-3.628 12.443-11.342 14.388-9.398 12.184-13.48 18.147-8.426 14.518.778 1.166 2.01-.194 30.46-6.481 16.462-2.982 19.637-3.37 8.88 4.148.971 4.213-3.5 8.62-20.998 5.184-24.628 4.926-36.682 8.685-.454.324.519.648 16.526 1.555 7.065.389h17.304l32.21 2.398 8.426 5.574 5.055 6.805-.843 5.184-12.962 6.611-17.498-4.148-40.83-9.721-14-3.5h-1.944v1.167l11.666 11.406 21.387 19.314 26.767 24.887 1.36 6.157-3.434 4.86-3.63-.518-23.526-17.693-9.073-7.972-20.545-17.304h-1.36v1.814l4.73 6.935 25.017 37.59 1.296 11.536-1.814 3.76-6.481 2.268-7.13-1.297-14.647-20.544-15.1-23.138-12.185-20.739-1.49.843-7.194 77.448-3.37 3.953-7.778 2.981-6.48-4.925-3.436-7.972 3.435-15.749 4.148-20.544 3.37-16.333 3.046-20.285 1.815-6.74-.13-.454-1.49.194-15.295 20.999-23.267 31.433-18.406 19.702-4.407 1.75-7.648-3.954.713-7.064 4.277-6.286 25.47-32.405 15.36-20.092 9.917-11.6-.065-1.686h-.583L44.07 198.125l-12.055 1.555-5.185-4.86.648-7.972 2.463-2.593 20.35-13.999-.064.065Z"/></svg>',
  codex: '<svg viewBox="100 100 411 411" fill="currentColor" aria-hidden="true"><path fill-rule="evenodd" d="M252.794 108.802C289.191 99.0484 326.265 110.305 351.148 135.135C385.113 126.072 422.85 134.862 449.492 161.505C476.136 188.149 484.925 225.888 475.862 259.85V259.854C500.696 284.735 511.95 321.81 502.198 358.207C492.447 394.602 464.161 421.084 430.215 430.217C421.083 464.162 394.603 492.448 358.206 502.199C321.812 511.951 284.734 500.693 259.852 475.864C225.887 484.927 188.15 476.137 161.507 449.495C134.864 422.851 126.073 385.111 135.136 351.149C110.304 326.266 99.0496 289.192 108.801 252.795C118.552 216.4 146.84 189.918 180.784 180.785C189.917 146.841 216.396 118.553 252.794 108.802ZM374.292 407.145C374.292 411.271 372.092 415.086 368.517 417.148L283.723 466.102C302.487 480.585 327.555 486.459 352.217 479.852C386.997 470.532 410.068 439.312 410.555 405.006V317.717C410.555 315.08 409.125 312.621 406.843 311.303L374.292 292.509V407.145ZM251.868 415.897C248.296 417.959 243.893 417.959 240.317 415.897L155.526 366.942C152.366 390.436 159.811 415.08 177.866 433.136H177.863C203.325 458.594 241.896 462.962 271.85 446.232L347.449 402.586C349.735 401.268 351.148 398.8 351.148 396.163V358.579L251.868 415.897ZM368.602 220.628C366.319 219.309 363.474 219.318 361.191 220.637L328.641 239.431L427.921 296.749C431.496 298.811 433.697 302.627 433.697 306.752V404.661C455.622 395.654 473.244 376.881 479.851 352.218C489.169 317.442 473.668 281.85 444.201 264.274L368.602 220.628ZM177.303 206.34C155.377 215.348 137.756 234.122 131.148 258.783C121.832 293.561 137.331 329.153 166.799 346.727L242.398 390.373C244.68 391.692 247.525 391.684 249.807 390.366L282.357 371.572L183.078 314.253C179.504 312.189 177.303 308.375 177.303 304.251V206.34ZM259.849 279.145V331.858L305.5 358.213L351.15 331.858V279.145L305.5 252.789L259.849 279.145ZM327.276 144.9C308.512 130.418 283.445 124.543 258.782 131.15C224.002 140.471 200.931 171.691 200.445 205.995V293.286C200.445 295.923 201.875 298.381 204.158 299.7L236.707 318.493V203.856C236.707 199.731 238.909 195.916 242.483 193.853L327.276 144.9ZM433.137 177.867C407.675 152.407 369.103 148.038 339.149 164.769L263.55 208.415C261.265 209.734 259.852 212.202 259.852 214.838V252.423L359.132 195.105C362.703 193.041 367.108 193.041 370.682 195.105L455.473 244.06C458.635 220.567 451.189 195.922 433.135 177.867H433.137Z"/></svg>'
}
const view = { key: sessionStorage.getItem('adminKey') || '', data: null, joining: null, joins: new Map(), legacyOpen: new Set(), settingsFor: null, chartProvider: 'all', chartRange: '14d', editing: false, history: null, historyAt: -Infinity }
const status = $('#status')
const report = error => { status.textContent = error.message }

function element(tag, className, ...children) {
  const node = document.createElement(tag)
  if (className) node.className = className
  node.append(...children.filter(child => child != null))
  return node
}

function button(text, className, run) {
  const node = element('button', className, text)
  node.type = 'button'
  node.addEventListener('click', async () => {
    node.disabled = true
    try {
      await run()
    } catch (error) {
      report(error)
    } finally {
      node.disabled = false
    }
  })
  return node
}

async function call(path, body, token = view.key) {
  const response = await fetch(path, {
    method: body ? 'POST' : 'GET',
    headers: { ...(token && { Authorization: `Bearer ${token}` }), ...(body && { 'Content-Type': 'application/json' }) },
    body: body && JSON.stringify(body)
  })
  const data = await response.json()
  if (!response.ok) throw Object.assign(new Error(data.error || 'Request failed.'), { status: response.status })
  return data
}

// Overlapping loads render in the order they started, so a slow stale reply never replaces a newer one.
let loads = 0
async function load() {
  const ticket = ++loads
  // Weekly history for the forecasts. Maintenance records a reading every five minutes, so it is fetched less often
  // than the status, and a failed fetch keeps the last one.
  const due = performance.now() - view.historyAt > 240000
  const [data, history] = await Promise.all([call('/proxy/api/status'), due ? call('/proxy/api/history', null, '').catch(() => null) : null])
  if (ticket !== loads) return
  if (history) [view.history, view.historyAt] = [history.accounts, performance.now()]
  view.data = data
  view.receivedAt = performance.now()
  render()
}

// Advance the server's time with elapsed time, independent of the browser's clock.
const now = () => view.data.server_time + performance.now() - view.receivedAt
const plural = (count, word) => `${count} ${word}${count === 1 ? '' : 's'}`
const compact = new Intl.NumberFormat('en-US', { notation: 'compact', maximumFractionDigits: 1 })

// Short countdown, such as 4d, 5h or 12m.
function short(time) {
  const minutes = Math.max(0, Math.round((time - now()) / 60000))
  if (minutes < 60) return `${minutes}m`
  // Minutes under a day, so a window opened moments ago doesn't read as untouched.
  if (minutes < 1440) return `${Math.floor(minutes / 60)}h${minutes % 60 ? ` ${minutes % 60}m` : ''}`
  return `${Math.round(minutes / 1440)}d`
}

function ago(seconds) {
  if (!seconds) return 'never'
  const minutes = Math.round((now() / 1000 - seconds) / 60)
  if (minutes < 1) return 'just now'
  if (minutes < 60) return `${minutes}m ago`
  if (minutes < 1440) return `${Math.round(minutes / 60)}h ago`
  return `${Math.round(minutes / 1440)}d ago`
}

const left = window => Math.max(0, 100 - window.used)
const tone = percent => percent >= 50 ? 't-good' : percent >= 20 ? 't-warn' : 't-bad'
const find = (account, name) => account.windows.find(window => window.name === name)
const resetOf = window => window?.reset ? Date.parse(window.reset) : null
const weeklyWindow = account => find(account, 'seven_day') || find(account, 'gemini-weekly')
function windowHours(name) {
  if (name === 'five_hour' || name.endsWith('-5h')) return 5
  if (name === 'seven_day' || name.startsWith('seven_day_') || name.endsWith('-weekly')) return 168
  return null
}
// Weekly limits of one model family, such as seven_day_fable. The server only sends those for models that can be picked.
const modelWindows = list => [...new Set(list.flatMap(account => account.windows.map(window => window.name).filter(name => name.startsWith('seven_day_'))))].sort()
const familyOf = name => name[10].toUpperCase() + name.slice(11)
// Nominal capacity estimates, not provider-reported quota amounts. Unknown plans have no estimate.
const capacityOf = account => account.provider === 'codex' ? ({ plus: 1, prolite: 5 })[account.plan] : 1

// Every enabled account counts toward the pool, exhausted ones at 0%, so the bars and the forecast agree.
const poolAccounts = list => list.filter(account => account.state !== 'disabled')

// Share of the window still to come. Quota left beyond this mark is ahead of an even pace.
function paceOf(window) {
  const reset = resetOf(window)
  const span = window ? windowHours(window.name) : null
  if (!reset || !span) return null
  return Math.min(Math.max((reset - now()) / (span * 3600000), 0), 1)
}

const palette = ['#3987e5', '#199e70', '#d95926', '#9085e9', '#d55181']

// Slots follow name order among members who have used the pool, so colours hold while usage shifts.
function colorOf(name) {
  const used = view.data.members.filter(member => member.total).map(member => member.name).sort()
  const index = used.indexOf(name)
  return index < 0 ? 'var(--muted)' : palette[index % palette.length]
}

// A member's name in their colour, matching their bar parts and chart line.
function named(name, className = 'who-tag') {
  const node = element('span', className, name)
  node.style.color = colorOf(name)
  return node
}

// Quota left fills from the left in its status colour and the used part splits into the members who
// used it, so one bar answers both how much is left and who spent the rest.
function budget(percent, shares, pace) {
  const track = element('div', 'track')
  if (percent > 0) {
    const fill = element('i', percent >= 100 ? `${tone(percent)} end` : tone(percent))
    fill.style.width = `${percent}%`
    track.append(fill)
  }
  const used = 100 - percent
  const total = shares.reduce((sum, [, value]) => sum + value, 0)
  // Shares within half a point of the used part fill it, so rounding never leaves a sliver of empty track.
  const fills = total > 0 && total > used - 0.5
  const scale = fills ? used / total : 1
  // Hovering the used group widens its tiny members until they are visible.
  const group = element('span', 'used')
  group.style.setProperty('--rest', `${used - total * scale}%`)
  for (const [name, value] of shares) {
    const part = element('i')
    part.style.setProperty('--width', value * scale)
    part.style.setProperty('--c', colorOf(name))
    part.dataset.pct = value < 0.1 ? '<0.1' : value < 1 ? value.toFixed(1) : Math.round(value)
    part.dataset.member = name
    part.tabIndex = 0
    part.setAttribute('aria-label', `${name}, ${part.dataset.pct}%`)
    group.append(part)
  }
  if (fills) group.lastChild.classList.add('end')
  if (total > 0) track.append(group)
  const bar = element('div', 'bar', track)
  if (pace != null) {
    const mark = element('b', 'pace')
    mark.style.left = `${pace * 100}%`
    bar.append(mark)
  }
  return bar
}

const ranked = entries => entries.filter(([, used]) => used > 0).sort((a, b) => b[1] - a[1])

// Highlights one member's share everywhere, or clears it with null.
function focusMember(selected) {
  for (const track of document.querySelectorAll('.bar .track, #chart .plot')) highlight(track, selected)
  $('.board').classList.toggle('member-focus', !!selected)
  for (const member of document.querySelectorAll('#members .member')) member.classList.toggle('selected', member.dataset.person === selected)
}

function memberHover(node, name) {
  node.addEventListener('pointerenter', () => focusMember(name))
  node.addEventListener('pointerleave', () => focusMember(null))
  node.addEventListener('focusin', () => focusMember(name))
  node.addEventListener('focusout', () => focusMember(null))
  return node
}


const resetsIn = reset => element('span', null, element('span', 'reset-word', 'resets in '), short(reset))

function quota(window, shares = [], badge = null, pace = paceOf(window), showUnstarted = true) {
  if (!window) return element('div', 'quota muted', '–')
  const percent = left(window)
  const reset = resetOf(window)
  return element('div', 'quota',
    element('div', 'line', element('b', 'num', `${Math.round(percent)}%`), element('span', 'note muted', badge, reset ? resetsIn(reset) : showUnstarted ? 'not started' : null)),
    budget(percent, shares, pace))
}


function compactQuota(window, fallback, badge = null) {
  const reset = resetOf(window)
  const value = window ? `${Math.round(left(window))}%` : fallback
  return element('div', 'quota compact-quota',
    element('div', 'line',
      element('b', 'num muted', value),
      element('span', 'note muted', badge, reset ? resetsIn(reset) : null)))
}

function accountRow(account, owner, cols) {
  const editing = owner && view.editing
  const disabled = account.state === 'disabled'
  const resting = account.state === 'exhausted' || account.state === 'cooling down'
  const compactRow = disabled || account.state === 'exhausted'
  const signIn = account.state === 'needs sign-in'
  const email = account.email || sessionStorage.getItem(`enrolled:${account.id}`) || 'Unnamed account'
  const label = element(editing ? 'button' : 'span', editing ? 'email editable' : 'email', account.name || email)
  const title = element('div', 'name', label)
  // Only plans that count for more of the pool than the base plan get a chip.
  const weight = capacityOf(account)
  if (weight > 1) title.append(element('span', 'weight', `${weight}×`))
  // Exhausted and cooling-down accounts are greyed out instead of tagged, with the state in the name's tip.
  const state = account.state[0].toUpperCase() + account.state.slice(1)
  if (resting) {
    label.dataset.tip = state
    if (!editing) label.tabIndex = 0
  }
  if (account.next) title.append(element('span', 'badge next', 'Next'))
  else if (signIn) {
    const badge = joinTrigger(element('button', 'badge sign-in', state), account.provider, account.id)
    badge.dataset.tip = 'Sign in again'
    title.append(badge)
  } else if (account.state !== 'available' && !resting) title.append(element('span', 'badge', state))
  // Billing dates are estimates. Members see them in the week before they matter, the owner always in manage mode.
  const renews = Date.parse(account.renews)
  const soon = renews - now() < 7 * 86400000
  if (soon || editing && renews) {
    const verb = account.ends ? 'Ends' : 'Renews'
    const text = soon ? short(renews) : new Date(renews).toLocaleDateString(undefined, { month: 'short', day: 'numeric' })
    const badge = element('span', `badge renewal${soon ? ' soon' : ''}${account.ends ? ' ends' : ''}`, text)
    badge.dataset.tip = soon ? `${verb} in ${text}` : `${verb} ${text}`
    badge.setAttribute('aria-label', badge.dataset.tip)
    badge.insertAdjacentHTML('afterbegin', `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true"><path d="${calendarIcon}"/></svg>`)
    title.append(badge)
  }
  if (editing) {
    label.type = 'button'
    label.setAttribute('aria-label', `Rename account ${account.name || email}`)
    label.addEventListener('click', () => editName(account.name || '', email, title,
      name => call('/proxy/api/accounts', { id: account.id, name })))
    title.append(element('div', 'row-actions', iconButton(`Remove ${email}`, trashIcon, 'danger', async () => {
      if (!await ask(`Remove ${email}?`, 'Its sign-in is deleted from the pool. Adding it back needs a new sign-in.', 'Remove', true)) return
      await call('/proxy/api/accounts', { id: account.id, delete: true })
      await load()
    })))
  }
  const recent = account.last_used ? account.last_members || [] : []
  const details = [element('span', 'used-by', `Used ${ago(account.last_used)}`,
    ...recent.flatMap((name, index) => [index ? ', ' : ' by ', named(name)]))]
  // Maintenance checks every five minutes, so an older reading means checks are failing.
  // Accounts that need a sign-in are not checked, and their badge already says why.
  const checked = Date.parse(account.checked_at)
  if (!signIn && now() - checked > 20 * 60000) {
    const stale = element('span', 'stale', `Limits from ${ago(checked / 1000)}`)
    stale.dataset.tip = 'Limit checks for this account are failing, so these numbers may be out of date'
    stale.tabIndex = 0
    details.push(stale)
  }
  const identity = element('div', 'identity')
  if (editing) identity.append(ownerSwitch(`Route requests to ${email}`, !disabled, `account:${account.id}`, '/proxy/api/accounts', enabled => ({ id: account.id, disabled: !enabled })))
  if (compactRow && !label.dataset.tip && account.last_used) {
    label.dataset.tip = `Used ${ago(account.last_used)}${recent.length ? ` by ${recent.join(', ')}` : ''}`
  }
  identity.append(element('div', 'account', title, compactRow ? null : element('div', 'account-details', ...details.map(detail => element('span', '', detail)))))
  const cells = [identity]
  if (compactRow) {
    const week = cols.weekly ? find(account, cols.weekly) : cols.shareWindow ? find(account, cols.shareWindow) : null
    const extraCount = cols.weekly || cols.session ? cols.extras.length + 1 : Math.max(0, cols.extras.length - 1)
    cells.push(compactQuota(week, state, bankedResets(account, owner && !disabled)),
      ...Array.from({ length: extraCount }, () => element('div', 'quota')))
  } else if (cols.weekly || cols.session) {
    const week = cols.weekly ? find(account, cols.weekly) : null
    const session = cols.session ? find(account, cols.session) : null
    const shares = ranked(Object.entries(account.members || {}))
    // Without weekly quota the session has nothing to spend until the week resets.
    const sessionCell = (account.provider === 'codex' || account.provider === 'antigravity') && week && !session ? element('div', 'quota')
      : week && session && left(week) === 0 ? quota({ ...session, used: 100, reset: week.reset }, [], null, null)
      : quota(session)
    // Weekly quota that resets within a day, with more left than an even pace would leave, is lost unless used now.
    const untilReset = week ? resetOf(week) - now() : 0
    const expiring = !disabled && untilReset > 0 && untilReset < 86400000 && left(week) >= Math.max(10, paceOf(week) * 100)
    const weekCell = element('div', expiring ? 'account-week expiring' : 'account-week', quota(week, shares, bankedResets(account, owner && !disabled)))
    if (expiring) weekCell.setAttribute('aria-description', 'Weekly quota resets soon with plenty left. Use it now.')
    sessionCell.dataset.label = cols.sessionShortLabel || 'Session'
    cells.push(weekCell, ...cols.extras.map(extra => {
      const cell = extra.name === 'seven_day_fable' || find(account, extra.name) ? quota(find(account, extra.name)) : element('div', 'quota')
      cell.dataset.label = extra.shortLabel || extra.label
      return cell
    }), sessionCell)
  } else {
    const shares = ranked(Object.entries(account.members || {}))
    cells.push(...cols.extras.map(extra => {
      const window = find(account, extra.name)
      const cell = window ? quota(window, extra.name === cols.shareWindow ? shares : []) : element('div', 'quota')
      cell.dataset.label = extra.shortLabel || extra.label
      return cell
    }))
  }
  const rowClass = [disabled ? 'row off' : resting ? 'row resting' : 'row', compactRow ? 'compact' : ''].filter(Boolean).join(' ')
  return element('div', rowClass, ...cells)
}

const checkIcon = 'm5 12 5 5L20 7'

// Swaps the name for an input in the same spot, so nothing else moves.
function editName(value, placeholder, title, saveName, overlay = false) {
  const original = [...title.childNodes]
  // Enter saves and Escape or leaving the field cancels, so the editor needs no buttons.
  let done = false
  const restore = () => {
    if (done) return
    done = true
    if (overlay) form.remove()
    else title.replaceChildren(...original)
    title.querySelector('.editable')?.focus()
  }
  const form = element('form', overlay ? 'name-editor overlay' : 'name-editor')
  const input = element('input')
  input.value = value
  input.placeholder = placeholder
  input.maxLength = 80
  input.setAttribute('aria-label', 'Display name')
  let saving = false
  input.addEventListener('keydown', event => {
    if (event.key === 'Escape') { event.preventDefault(); restore() }
  })
  input.addEventListener('blur', () => { if (!saving) restore() })
  form.append(input)
  form.addEventListener('submit', async event => {
    event.preventDefault()
    saving = true
    try {
      await saveName(input.value)
      await load()
    } catch (error) {
      report(error)
      saving = false
      input.focus()
    }
  })
  if (overlay) title.append(form)
  else title.replaceChildren(form)
  input.focus()
  input.select()
}

// A badge beside the weekly reset time. The owner can choose which reset to use.
function bankedResets(account, owner) {
  // The server lists them soonest to expire first.
  const credits = account.reset_credits || []
  if (!credits.length) return null
  const expiresAt = credit => new Date(credit.expires_at).toLocaleString(undefined, { month: 'short', day: 'numeric', hour: 'numeric', minute: '2-digit' })
  const label = `${plural(credits.length, 'banked reset')}, next expires in ${short(Date.parse(credits[0].expires_at))}`
  const tip = () => [
    ...credits.map(credit => {
      const row = element('div', 'tip-row', `Expires ${expiresAt(credit)}`, element('span', 'v', `in ${short(Date.parse(credit.expires_at))}`))
      // Claude names its resets, which differ in what they clear. Names are long, so they wrap above the expiry.
      return credit.label ? element('div', 'tip-reset', element('div', '', credit.label), row) : row
    }),
    owner ? element('div', 'tip-row total', 'Click to choose a reset') : null].filter(Boolean)
  if (!owner) {
    const badge = element('span', 'reset-badge', `↺ ${credits.length}`)
    badge.dataset.tip = ''
    badge.tip = tip
    badge.setAttribute('aria-label', label)
    badge.tabIndex = 0
    return badge
  }
  const badge = button(`↺ ${credits.length}`, 'reset-badge', async () => {
    const choices = element('fieldset', 'reset-choices')
    choices.setAttribute('aria-label', 'Banked reset')
    for (const [index, credit] of credits.entries()) {
      const input = element('input')
      input.type = 'radio'
      input.name = 'reset-credit'
      input.value = credit.id
      input.checked = index === 0
      choices.append(element('label', 'reset-choice', input, element('span', '',
        element('span', '', credit.label || `Banked reset ${index + 1}`),
        element('span', 'muted small', `Expires ${expiresAt(credit)}`))))
    }
    const text = element('div', '', element('p', '', `Choose one reset to use on ${account.name || account.email} now.`), choices)
    if (!await ask('Use a banked reset?', text, 'Use reset')) return
    const result = await call('/proxy/api/resets', { id: account.id, credit_id: choices.querySelector(':checked').value })
    // A successful reset shows in the refreshed limits, so only problems get a message.
    const messages = { already_redeemed: 'This reset was already used.', nothing_to_reset: 'No eligible usage window needs resetting.', no_credit: 'This reset is no longer available.' }
    status.textContent = [messages[result.code], !result.refreshed && 'Limits could not refresh yet.'].filter(Boolean).join(' ')
    await load().catch(() => { status.textContent += ' The page could not refresh yet.' })
  })
  badge.dataset.tip = ''
  badge.tip = tip
  badge.setAttribute('aria-label', `Use a banked reset for ${account.name || account.email}`)
  return badge
}

// Use the same capacity weights for quota left, pace and member contributions.
function poolWindow(usable, name) {
  if (!usable.length || usable.some(account => !capacityOf(account) || !find(account, name))) return null
  const capacity = usable.reduce((sum, account) => sum + capacityOf(account), 0)
  const hasPace = windowHours(name) != null
  return {
    left: usable.reduce((sum, account) => sum + left(find(account, name)) * capacityOf(account), 0) / capacity,
    pace: hasPace ? usable.reduce((sum, account) => sum + (paceOf(find(account, name)) ?? 1) * capacityOf(account), 0) / capacity : null
  }
}

// Member use of the remaining accounts, on the same capacity scale as the pool's quota left.
function poolShares(list) {
  if (!list.every(account => capacityOf(account))) return []
  const capacity = list.reduce((sum, account) => sum + capacityOf(account), 0)
  const totals = {}
  for (const account of list) for (const [name, used] of Object.entries(account.members || {})) totals[name] = (totals[name] || 0) + used * capacityOf(account) / capacity
  return ranked(Object.entries(totals))
}

function poolCell(label, pool, shares, hideStandardCaption = false) {
  if (!pool) return element('div', 'pool empty muted', label === 'weekly' ? 'Weekly pool not reported' : '')
  const standard = label === 'weekly' || label === 'session'
  const caption = hideStandardCaption && standard ? null : element('span', 'metric-label', { weekly: 'Weekly pool', session: '5-hour session' }[label] || label)
  const number = element('div', 'pool-number', element('b', '', `${Math.round(pool.left)}`), element('span', 'percent', '%'), element('span', 'left-label', 'left'))
  return element('div', `pool ${label === 'weekly' ? 'week' : 'session'}-pool`,
    element('div', 'pool-value', number, caption), budget(pool.left, shares, pool.pace))
}

const hour = 3600000
const week = 168 * hour

// A weekday and hour within the coming week, a date further out.
function when(time) {
  return new Date(time).toLocaleString(undefined, Math.abs(time - now()) < 6 * 86400000 ? { weekday: 'short', hour: 'numeric' } : { month: 'short', day: 'numeric' })
}

// One provider's weekly pool over time, as a share of every enabled account's weekly limit. It is recorded from
// the history, then projected at the last day's burn rate. The projection spends accounts in order of their weekly
// reset, soonest first, since quota left at a reset is lost, and refills each one when its week ends. Five-hour limits
// and banked resets are left out.
function forecast(list, from, to) {
  const accounts = list.filter(account => account.state !== 'disabled' && weeklyWindow(account))
  if (!accounts.length || accounts.some(account => !capacityOf(account))) return null
  const start = now()
  const step = hour / 2
  // Plan weights scale each account's share, so a 5× plan counts five times as much.
  const capacity = accounts.reduce((sum, account) => sum + capacityOf(account), 0)
  // Each account's readings in time order, ending with the live one.
  const readings = accounts.map(account => {
    const window = weeklyWindow(account)
    return [...(view.history?.[account.id] || []).filter(([at]) => at < start).map(([at, used, reset]) => ({ at, used, reset })),
      { at: start, used: window.used, reset: resetOf(window) }]
  })
  const leftAt = (reading, time) => reading.reset && reading.reset <= time ? 100 : Math.max(0, 100 - reading.used)

  // A reading covers the hour after it, so a gap in the history breaks the line instead of bridging it.
  const recorded = []
  const cursors = readings.map(() => -1)
  for (let time = Math.ceil(from / step) * step; ; time += step) {
    if (time >= start) time = start
    let total = 0
    for (const [index, list] of readings.entries()) {
      while (cursors[index] + 1 < list.length && list[cursors[index] + 1].at <= time) cursors[index]++
      const reading = list[cursors[index]]
      if (!reading || time - reading.at > hour) { total = null; break }
      total += leftAt(reading, time) * capacityOf(accounts[index])
    }
    recorded.push({ time, value: total })
    if (time === start) break
  }

  // Quota spent over the last day. A later reset time means a new week, which began with nothing used.
  const since = Math.max(start - 24 * hour, ...readings.map(list => list[0].at))
  let drained = 0
  for (const [index, list] of readings.entries()) {
    const inside = list.filter(reading => reading.at >= since)
    for (let k = 1; k < inside.length; k++) {
      const before = inside[k - 1], after = inside[k]
      const fresh = before.reset && (before.reset <= after.at || after.reset - before.reset > hour)
      drained += (fresh ? after.used : Math.max(0, after.used - before.used)) * capacityOf(accounts[index])
    }
  }
  // Until most of a day is recorded, the burn rate is each account's average since its week began, which needs no
  // history. A week opened in the last few hours counts as six hours old, so its first requests don't read as a steep rate.
  const burn = start - since >= 20 * hour ? drained / ((start - since) / hour) : accounts.reduce((sum, account) => {
    const window = weeklyWindow(account)
    const reset = resetOf(window)
    return reset ? sum + window.used * capacityOf(account) / Math.max((start - (reset - week)) / hour, 6) : sum
  }, 0)

  const state = accounts.map(account => ({
    capacity: capacityOf(account),
    left: left(weeklyWindow(account)),
    reset: resetOf(weeklyWindow(account))
  }))
  const value = () => state.reduce((sum, account) => sum + account.left * account.capacity, 0)
  const projected = [{ time: start, value: value() }]
  const jumps = []
  let empty = null
  for (let time = start + step; time <= to; time += step) {
    for (const account of state) {
      if (!account.reset || account.reset > time) continue
      jumps.push({ time: account.reset, gain: (100 - account.left) * account.capacity })
      account.left = 100
      account.reset = null
    }
    let need = (burn || 0) * step / hour
    for (const account of state.filter(account => account.left > 0).sort((a, b) => (a.reset ?? Infinity) - (b.reset ?? Infinity))) {
      if (need <= 0) break
      const take = Math.min(account.left * account.capacity, need)
      account.left -= take / account.capacity
      need -= take
      // An untouched week starts with its first use.
      account.reset ??= time + week
      if (account.left < 1e-6) account.left = 0
    }
    if (value() < capacity / 2) empty ??= time
    projected.push({ time, value: value() })
  }
  // Resets within ninety minutes of each other read as one step.
  const resets = []
  for (const jump of jumps.sort((a, b) => a.time - b.time)) {
    const last = resets.at(-1)
    if (last && jump.time - last.time < 1.5 * hour) last.gain += jump.gain
    else resets.push({ ...jump })
  }
  const hasHistory = start - since >= 6 * hour
  const share = series => series.map(point => ({ time: point.time, value: point.value == null ? null : point.value / capacity }))
  return {
    recorded: share(recorded),
    projected: share(projected),
    resets: resets.map(reset => ({ time: reset.time, gain: reset.gain / capacity })).filter(reset => reset.gain >= 0.5),
    burn: burn / capacity,
    empty: hasHistory ? empty : null
  }
}

// A value beside its mark, such as a provider's icon or the layers icon for every provider together.
function iconValue(icon, label, text) {
  const node = element('span', 'day-split')
  node.innerHTML = icon
  node.append(text)
  node.setAttribute('aria-label', `${label} ${text}`)
  return node
}

// A chart's SVG layer, stretched over its plot, with helpers for its paths and their fades.
function plotSVG() {
  const node = (tag, attributes) => {
    const created = document.createElementNS('http://www.w3.org/2000/svg', tag)
    for (const [key, value] of Object.entries(attributes)) created.setAttribute(key, value)
    return created
  }
  const defs = node('defs', {})
  const svg = node('svg', { viewBox: '0 0 100 100', preserveAspectRatio: 'none', 'aria-hidden': 'true' })
  svg.append(defs)
  // A fill fading from the colour at the given opacity to nothing at the baseline.
  svg.fade = (id, color, opacity) => {
    const fade = node('linearGradient', { id, x2: '0', y2: '1' })
    for (const [offset, value] of [[0, opacity], [1, 0]]) fade.append(node('stop', { offset, 'stop-color': color, 'stop-opacity': value }))
    defs.append(fade)
    return `url(#${id})`
  }
  // Paths carry their member, so hovering a member or provider highlights its line.
  svg.path = (className, member, d, paint) => {
    const path = node('path', { class: className, d, ...paint })
    path.dataset.member = member
    return path
  }
  return svg
}

// A chart's reading for the hovered moment, beside the pointer so it stays where the eye is. Keyboard readings sit
// halfway up the plot. Calling it without content hides it.
function hoverReadout(plot) {
  const box = element('div', 'readout')
  box.hidden = true
  box.setAttribute('aria-live', 'polite')
  plot.append(box)
  // Measured once per hover, since reading layout on every pointer move is slow.
  let bounds = null
  plot.addEventListener('pointerenter', () => { bounds = plot.getBoundingClientRect() })
  const show = (left, content, event) => {
    box.hidden = !content
    if (!content) return
    box.replaceChildren(...content.filter(Boolean))
    box.style.left = `${left}%`
    show.move(event)
    box.classList.toggle('flip', left > 55)
  }
  show.bounds = () => bounds ??= plot.getBoundingClientRect()
  show.move = event => { box.style.top = `${event ? event.clientY - show.bounds().top : plot.clientHeight / 2}px` }
  return show
}

// Each provider's weekly pool over the last three days and the next eleven, drawn like the daily tokens chart: how it
// went, when it runs out and when it refills. Refills show as steps.
function poolChart(accounts) {
  const start = now()
  const from = start - 3 * 86400000, to = start + 11 * 86400000
  const pools = Object.keys(providerColors)
    .map(name => ({ name, model: forecast(accounts.filter(account => account.provider === name), from, to) }))
    .filter(pool => pool.model)
  // Inline legend with each provider's current pool %, plus run-out warnings when projected.
  const legend = pools.length ? element('span', 'chart-legend', ...pools.map(({ name, model }) => {
    const item = iconValue(icons[name], names[name], `${Math.round(model.projected[0].value)}%`)
    item.addEventListener('pointerenter', () => highlight($('#pool-chart .plot'), name))
    item.addEventListener('pointerleave', () => highlight($('#pool-chart .plot'), null))
    return item
  })) : null
  const empties = pools.filter(({ model }) => model.empty)
  const head = element('div', 'chart-head',
    element('span', 'chart-title', element('span', 'chart-label', 'Weekly pool left'), legend),
    empties.length ? element('span', 'chart-note', 'Runs out', ...empties.map(({ name, model }) => iconValue(icons[name], names[name], when(model.empty)))) : null)
  if (!pools.length) return [head, element('p', 'muted small', 'No weekly limits reported yet')]
  const x = time => (time - from) / (to - from) * 100
  const y = value => 100 - value
  const plot = element('div', 'plot pool-plot')
  for (const share of [0, 50, 100]) {
    const line = element('div', 'gridline', element('span', '', share ? `${share}%` : '0'))
    line.style.bottom = `${share}%`
    plot.append(line)
  }
  const svg = plotSVG()
  const at = point => `${+x(point.time).toFixed(2)},${+y(point.value).toFixed(2)}`
  for (const { name, model } of pools) {
    const color = providerColors[name]
    const fills = { past: svg.fade(`pool-past-${name}`, color, .16), ahead: svg.fade(`pool-ahead-${name}`, color, .06) }
    const shape = (points, kind) => {
      const line = `M${points.map(at).join(' L')}`
      svg.append(svg.path('area', name, `${line} L${x(points.at(-1).time)},100 L${x(points[0].time)},100 Z`, { fill: fills[kind] }),
        svg.path(kind === 'past' ? 'line' : 'line projected', name, line, { fill: 'none', stroke: color, 'vector-effect': 'non-scaling-stroke' }))
    }
    // The recorded line breaks at gaps in the history.
    model.recorded.reduce((runs, point) => {
      if (point.value == null) runs.push([])
      else runs.at(-1).push(point)
      return runs
    }, [[]]).filter(run => run.length > 1).forEach(run => shape(run, 'past'))
    shape(model.projected, 'ahead')
  }
  plot.append(svg)

  const marker = (className, time, value, color) => {
    const node = element('div', className)
    node.style.left = `${x(time)}%`
    if (value != null) node.style.top = `${y(value)}%`
    if (color) node.style.setProperty('--c', color)
    plot.append(node)
    return node
  }
  marker('now-line', start)
  for (const { name, model } of pools) {
    if (model.empty) marker('empty-mark', model.empty, 0, providerColors[name])
    marker('now-dot', start, model.projected[0].value, providerColors[name])
  }

  // The hovered time and each provider's pool at that time read out beside the pointer, with a dot on each line.
  const guide = marker('guide', start)
  const dots = pools.map(({ name }) => marker('hover-dot', start, 0, providerColors[name]))
  const show = hoverReadout(plot)
  const valueAt = (model, time) => (time <= start ? model.recorded : model.projected).findLast(point => point.time <= time + 1)?.value ?? null
  let cursor = null
  const readout = (time, event) => {
    cursor = time
    plot.classList.toggle('hover', time != null)
    if (time == null) return show()
    guide.style.left = `${x(time)}%`
    const date = new Date(time).toLocaleString(undefined, { weekday: 'short', hour: 'numeric', minute: '2-digit' })
    show(x(time), [element('span', '', date), ...pools.map(({ name, model }, index) => {
      const value = valueAt(model, time)
      dots[index].hidden = value == null
      dots[index].style.left = `${x(time)}%`
      if (value != null) dots[index].style.top = `${y(value)}%`
      return iconValue(icons[name], names[name], value == null ? '–' : `${Math.round(value)}%`)
    }), time > start + hour / 4 && element('span', 'projected-note', 'projected')], event)
  }
  plot.addEventListener('pointermove', event => {
    const box = show.bounds()
    readout(from + Math.min(Math.max((event.clientX - box.left) / box.width, 0), 1) * (to - from), event)
  })
  plot.addEventListener('pointerleave', () => readout(null))
  plot.tabIndex = 0
  plot.setAttribute('role', 'group')
  plot.setAttribute('aria-label', 'Weekly pool left over time. Use the arrow keys to read it.')
  plot.addEventListener('keydown', event => {
    const moves = { ArrowLeft: -6 * hour, ArrowRight: 6 * hour }
    if (event.key in moves) readout(Math.min(Math.max((cursor ?? start) + moves[event.key], from), to))
    else if (event.key === 'Home') readout(from)
    else if (event.key === 'End') readout(to)
    else if (event.key === 'Escape') readout(null)
    else return
    event.preventDefault()
  })
  plot.addEventListener('blur', () => readout(null))

  // A faint line at each midnight and a label under every other day, every fourth on narrow screens.
  const axis = element('div', 'xaxis days')
  const midnight = new Date(from)
  midnight.setHours(0, 0, 0, 0)
  for (let index = 0; midnight.getTime() < to; index++, midnight.setDate(midnight.getDate() + 1)) {
    const noon = midnight.getTime() + 12 * hour
    if (midnight.getTime() > from) marker('day-line', midnight.getTime())
    if (index % 2 || x(noon) < 2 || x(noon) > 98) continue
    const day = element('span', index % 4 ? 'even' : '', new Date(noon).toLocaleDateString(undefined, { weekday: 'short', day: 'numeric' }))
    day.style.left = `${x(noon)}%`
    axis.append(day)
  }
  return [head, plot, axis]
}

function providerColumns(name, list) {
  if (name !== 'antigravity') {
    const windows = modelWindows(list)
    if (name === 'claude' && view.data.fable_enabled && !windows.includes('seven_day_fable')) windows.push('seven_day_fable')
    return {
      weekly: 'seven_day',
      session: 'five_hour',
      extras: windows.map(win => ({ name: win, label: `${familyOf(win)} weekly`, shortLabel: familyOf(win) }))
    }
  }
  const extras = []
  const seen = new Set()
  for (const account of list) {
    for (const window of account.windows) {
      if (window.name === 'gemini-weekly' || window.name === 'gemini-5h' || seen.has(window.name)) continue
      seen.add(window.name)
      const label = window.label || window.name
      extras.push({ name: window.name, label, shortLabel: label.replace(/ weekly$/i, '') })
    }
  }
  const hasGemini = list.some(account => find(account, 'gemini-weekly') || find(account, 'gemini-5h'))
  if (!hasGemini && extras.length > 0) {
    return { shareWindow: extras.find(extra => extra.name.endsWith('-weekly'))?.name || null, extras }
  }
  return { weekly: 'gemini-weekly', session: 'gemini-5h', extras }
}

function provider(name, list, owner, first = false) {
  const usable = poolAccounts(list)
  const cols = providerColumns(name, list)
  const logo = element('span', 'provider-mark')
  logo.innerHTML = icons[name]
  const heading = element('h2', '', names[name])
  const add = joinTrigger(element('button', 'icon-button'), name)
  setIcon(add, `Add ${names[name]} account`, plusIcon)
  heading.append(add)
  if (owner) {
    const gear = element('button', 'icon-button settings-gear')
    gear.type = 'button'
    gear.dataset.provider = name
    setIcon(gear, `${names[name]} settings`, gearIcon)
    gear.popoverTargetElement = $('#provider-settings')
    // Another provider's gear switches the open panel instead of closing it.
    gear.addEventListener('click', () => {
      gear.popoverTargetAction = view.settingsFor === name ? 'toggle' : 'show'
      view.settingsFor = name
      fillSettings()
    })
    heading.append(gear)
  }
  const identity = element('div', 'provider-identity', logo, element('div', '', heading))
  // An account whose week is spent has no session to use, so its 5-hour window counts as empty.
  const sessions = cols.session ? usable.filter(account => find(account, cols.session)).map(account => {
    const week = cols.weekly ? find(account, cols.weekly) : null
    return week && left(week) === 0 ? { ...account, windows: account.windows.map(window => window.name === cols.session ? { ...window, used: 100 } : window) } : account
  }) : []
  const sessionPool = cols.session ? poolWindow(sessions, cols.session) : null
  const hideStandard = !first && cols.extras.length === 0
  const weeklyAccounts = name === 'antigravity' ? usable.filter(account => find(account, cols.weekly)) : usable
  const extraCell = extra => {
    const accounts = usable.filter(account => find(account, extra.name))
    const pool = poolWindow(accounts, extra.name)
    if (!pool && extra.name === 'seven_day_fable') {
      return element('div', 'pool', element('span', 'metric-label', 'Fable weekly'), element('div', 'muted', 'Not reported'))
    }
    return poolCell(extra.label, pool, extra.name === cols.shareWindow ? poolShares(accounts) : [])
  }
  // The summary is the pool's own row in the account table, so its cells line up with the accounts below.
  const limits = cols.weekly || cols.session ? [
    poolCell('weekly', poolWindow(weeklyAccounts, cols.weekly), poolShares(weeklyAccounts), hideStandard),
    ...cols.extras.map(extraCell),
    poolCell('session', sessionPool, [], hideStandard)
  ] : cols.extras.map(extraCell)
  const head = element('div', 'provider-summary', identity, ...limits)
  const sectionClass = limits.length === 1 ? 'provider single-limit' : limits.length === 3 ? 'provider model-limits' : limits.length > 3 ? 'provider extra-limits' : 'provider'
  const section = element('section', sectionClass, head, ...list.map(account => accountRow(account, owner, cols)))
  if (limits.length > 3) section.style.setProperty('--limit-cols', limits.length)
  // Pointing at a provider picks out its line in the weekly pool chart.
  section.addEventListener('pointerenter', () => highlight($('#pool-chart .plot'), name))
  section.addEventListener('pointerleave', () => highlight($('#pool-chart .plot'), null))
  return section
}

function niceTop(max) {
  const raw = max / 3
  const power = 10 ** Math.floor(Math.log10(raw))
  const step = [1, 2, 2.5, 5, 10].map(factor => factor * power).find(step => step >= raw)
  return { step, top: Math.ceil(max / step) * step }
}

// Monotone cubic interpolation, so the curve never dips below zero or overshoots a day's value.
function curve(points) {
  if (points.length === 1) points = [{ x: 0, y: points[0].y }, { x: 100, y: points[0].y }]
  const slopes = points.slice(1).map((point, index) => (point.y - points[index].y) / (point.x - points[index].x))
  const tangents = points.map((_, index) => index === 0 ? slopes[0] : index === slopes.length ? slopes[index - 1]
    : slopes[index - 1] * slopes[index] <= 0 ? 0 : (slopes[index - 1] + slopes[index]) / 2)
  slopes.forEach((slope, index) => {
    if (!slope) { tangents[index] = tangents[index + 1] = 0; return }
    const a = tangents[index] / slope, b = tangents[index + 1] / slope, size = Math.hypot(a, b)
    if (size > 3) { tangents[index] = 3 / size * a * slope; tangents[index + 1] = 3 / size * b * slope }
  })
  const at = (x, y) => `${+x.toFixed(2)},${+y.toFixed(2)}`
  return points.slice(1).reduce((path, point, index) => {
    const from = points[index], dx = (point.x - from.x) / 3
    return `${path} C${at(from.x + dx, from.y + tangents[index] * dx)} ${at(point.x - dx, point.y - tangents[index + 1] * dx)} ${at(point.x, point.y)}`
  }, `M${at(points[0].x, points[0].y)}`)
}

const providerColors = { claude: '#d97757', codex: '#f5f5f7', antigravity: '#82aaff' }
const allIcon = '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="m12 4-9 4.5 9 4.5 9-4.5L12 4ZM3 13l9 4.5 9-4.5M3 17.5 12 22l9-4.5"/></svg>'

// Each member's daily tokens over the selected window, on all providers or one.
function chart(members) {
  const filter = view.chartProvider
  const fullLength = members[0]?.days?.claude?.length || 1
  const offset = view.chartRange === '14d' && fullLength > 14 ? fullLength - 14 : 0
  const length = fullLength - offset
  const providers = filter === 'all' ? Object.keys(providerColors) : [filter]
  const series = members.map(member => {
    const values = Array.from({ length }, (_, index) => providers.reduce((sum, provider) => sum + (member.days?.[provider]?.[offset + index] || 0), 0))
    return { name: member.name, values, total: values.reduce((a, b) => a + b, 0) }
  }).filter(item => item.total).sort((a, b) => b.total - a.total)
  const rangeToggle = fullLength > 14 ? element('div', 'filters range-filters', ...[['14d', '14d'], ['all', 'All']].map(([key, text]) => {
    const choice = element('button', '', text)
    choice.type = 'button'
    choice.setAttribute('aria-pressed', view.chartRange === key)
    choice.addEventListener('click', () => {
      view.chartRange = key
      drawChart()
      enter($('#chart'))
    })
    return choice
  })) : null
  const filters = element('div', 'filters', ...['all', ...Object.keys(providerColors)].map(provider => {
    const choice = element('button')
    const label = provider === 'all' ? 'All providers' : names[provider]
    choice.innerHTML = provider === 'all' ? allIcon : icons[provider]
    choice.setAttribute('aria-label', label)
    choice.type = 'button'
    choice.dataset.provider = provider
    choice.setAttribute('aria-pressed', provider === filter)
    choice.addEventListener('click', () => {
      view.chartProvider = provider
      // Members slide to their new order while the chart redraws from the left.
      const swap = () => {
        drawChart()
        drawMembers()
        enter($('#chart'))
        $(`#chart [data-provider="${provider}"]`).focus()
      }
      if (document.startViewTransition && !matchMedia('(prefers-reduced-motion: reduce)').matches) document.startViewTransition(swap)
      else swap()
    })
    return choice
  }))
  const label = element('span', 'chart-label', 'Daily tokens')
  const head = element('div', 'chart-head', label, element('div', 'chart-controls', rangeToggle, filters))
  if (!series.length) return [head, element('p', 'muted small', filter === 'all' ? 'No usage yet' : `No ${names[filter]} usage yet`)]
  const { step, top } = niceTop(Math.max(...series.flatMap(item => item.values)))
  const plot = element('div', 'plot')
  for (let value = 0; value <= top + step / 2; value += step) {
    const line = element('div', 'gridline', element('span', '', value ? compact.format(value) : '0'))
    line.style.bottom = `${value / top * 100}%`
    plot.append(line)
  }
  const span = Math.max(length - 1, 1)
  const x = index => length === 1 ? 50 : index / span * 100
  const svg = plotSVG()
  // The heaviest member is painted first, so lighter lines stay visible on top.
  series.forEach(({ name, values }, index) => {
    const line = curve(values.map((value, index) => ({ x: x(index), y: 100 - value / top * 100 })))
    svg.append(svg.path('area', name, `${line} L100,100 L0,100 Z`, { fill: svg.fade(`fade-${index}`, colorOf(name), .22) }),
      svg.path('line', name, line, { fill: 'none', stroke: colorOf(name), 'stroke-width': '2', 'vector-effect': 'non-scaling-stroke' }))
  })
  plot.append(svg)
  const last = Date.parse(`${view.data.today}T00:00:00Z`)
  const dayName = index => index === length - 1 ? 'Today' : new Date(last - (length - 1 - index) * 86400000).toLocaleDateString(undefined, { month: 'short', day: 'numeric', timeZone: 'UTC' })
  const byName = Object.fromEntries(series.map(item => [item.name, item.values]))
  const byMember = Object.fromEntries(members.map(member => [member.name, member]))
  const providerDay = (list, provider, index) => list.reduce((sum, member) => sum + (member?.days?.[provider]?.[offset + index] || 0), 0)
  // A member's provider bar shows the hovered day's split, and their whole history again afterwards.
  const daySplit = (row, index) => {
    const values = Object.fromEntries(providers.map(provider => [provider, index == null ? null : providerDay([byMember[row.dataset.person]], provider, index)]))
    const total = Object.values(values).reduce((sum, value) => sum + value, 0)
    for (const part of row.querySelectorAll('.mix i')) {
      const share = index == null ? +part.dataset.share : total ? values[part.dataset.provider] / total * 100 : 0
      part.style.width = `${share}%`
      part.hidden = !share
    }
  }
  // The hovered day's tokens read out beside the pointer, and each member row shows its tokens for that day.
  const show = hoverReadout(plot)
  const tokens = (icon, label, value) => iconValue(icon, label, compact.format(value))
  let shown = null
  const showDay = (index, total, event) => {
    shown = index
    if (index == null) show()
    else show(x(index), [element('span', '', dayName(index)), ...(filter !== 'all' ? [tokens(icons[filter], names[filter], total)]
      : [tokens(allIcon, 'All providers', total), ...providers.map(provider => tokens(icons[provider], names[provider], providerDay(members, provider, index)))])], event)
    for (const row of document.querySelectorAll('#members .member')) {
      const day = row.querySelector('.member-total > span')
      day.textContent = index == null ? day.dataset.today : `${compact.format(byName[row.dataset.person]?.[index] || 0)} ${index === length - 1 ? 'today' : `on ${dayName(index)}`}`
      daySplit(row, index)
    }
  }
  // Each hover column is centred on its day's point, so the edge columns overhang the plot by half.
  const cols = element('div', 'cols')
  if (length > 1) cols.style.inset = `0 ${-50 / span}%`
  for (let index = 0; index < length; index++) {
    const col = element('div', 'col')
    const total = series.reduce((sum, item) => sum + item.values[index], 0)
    col.tabIndex = 0
    col.addEventListener('pointerenter', event => showDay(index, total, event))
    // Rows and the readout change only with the day, so moving within it only moves the readout.
    col.addEventListener('pointermove', event => shown === index ? show.move(event) : showDay(index, total, event))
    col.addEventListener('focus', () => showDay(index, total))
    for (const type of ['pointerleave', 'blur']) col.addEventListener(type, () => showDay(null))
    col.setAttribute('aria-label', `${dayName(index)}: ${compact.format(total)} tokens`)
    cols.append(col)
  }
  plot.append(cols)
  plot.setAttribute('role', 'group')
  plot.setAttribute('aria-label', `Daily tokens per member${filter === 'all' ? '' : ` on ${names[filter]}`}`)
  const axis = element('div', 'xaxis')
  for (const index of new Set([0, Math.floor(span / 2), length - 1])) {
    const label = element('span', '', dayName(index))
    label.style.left = `${x(index)}%`
    axis.append(label)
  }
  if (length > 1) {
    axis.firstChild.style.left = '0'
    axis.lastChild.style.left = '100%'
  }
  return [head, plot, axis]
}

const drawChart = () => $('#chart').replaceChildren(...chart(view.data.members))
const drawPool = () => $('#pool-chart').replaceChildren(...poolChart(view.data.accounts))
const drawMembers = () => {
  const totalFor = member => view.chartProvider === 'all'
    ? member.total
    : (member.days?.[view.chartProvider] || []).reduce((sum, value) => sum + value, 0)
  const sorted = [...view.data.members].sort((a, b) => totalFor(b) - totalFor(a) || (b.last_used || 0) - (a.last_used || 0))
  // Replaced rows never fire pointerleave, so a highlight from the old rows is cleared here.
  focusMember(null)
  $('#members').replaceChildren(...sorted.map(member => memberRow(member, view.data.role === 'owner', view.chartProvider)))
}

// Dims every part of a bar or chart except the named member's.
function highlight(container, name) {
  if (!container) return
  container.classList.toggle('hl', !!name)
  for (const part of container.querySelectorAll('[data-member]')) part.classList.toggle('on', part.dataset.member === name)
}

function memberRow(member, owner, provider = 'all') {
  const selectedDays = provider === 'all' ? null : member.days?.[provider] || []
  const total = selectedDays ? selectedDays.reduce((sum, value) => sum + value, 0) : member.total
  const today = selectedDays ? selectedDays.at(-1) || 0 : member.today_total
  const lastUsed = selectedDays ? member.last_used_by_provider?.[provider] : member.last_used
  const mix = element('div', 'track mix')
  // Every shown provider gets a part, so hovering a day can resize them to that day's split. Unused ones are hidden.
  for (const name of provider === 'all' ? Object.keys(providerColors) : [provider]) {
    const used = member.days?.[name]?.reduce((a, b) => a + b, 0) || 0
    const part = element('i')
    part.dataset.provider = name
    part.dataset.share = total ? used / total * 100 : 0
    part.style.width = `${part.dataset.share}%`
    part.hidden = !used
    part.style.background = providerColors[name]
    mix.append(part)
  }
  const editable = owner && member.managed
  const name = element(editable ? 'button' : 'span', editable ? 'who editable' : 'who', member.name)
  name.style.color = colorOf(member.name)
  const title = element('div', 'member-title', name, member.paused ? element('span', 'badge', 'Paused') : null)
  const day =element('span', 'muted', `${compact.format(today)} today`)
  day.dataset.today = day.textContent
  const totals = element('div', 'member-total', element('b', 'num', compact.format(total)), day)
  // Like an account's recent members, the providers used within ten minutes of the member's last request.
  const recent = (provider === 'all' ? Object.keys(providerColors) : [provider])
    .filter(name => lastUsed && member.last_used_by_provider?.[name] >= lastUsed - 600)
  const time = element('div', 'member-time muted', ...recent.map(name => {
    const mark = element('span', 'used-on')
    mark.innerHTML = icons[name]
    mark.role = 'img'
    mark.setAttribute('aria-label', names[name])
    return mark
  }), element('span', '', ago(lastUsed)))
  // When and where the member was last active reads as part of their name line.
  title.append(time)
  const node = element('div', 'member', element('div', 'member-left', title, mix), totals)
  node.dataset.person = member.name
  node.style.viewTransitionName = `member-${view.data.members.indexOf(member)}`
  node.tabIndex = 0
  // The owner's actions appear after the last-used time while the row is hovered or focused.
  const actions = element('div', 'row-actions')
  if (owner && member.id) actions.append(iconButton(`Prompts from ${member.name}`, promptsIcon, '', () => openPrompts(member)))
  if (editable) {
    name.type = 'button'
    name.setAttribute('aria-label', `Rename member ${member.name}`)
    name.addEventListener('click', () => editName(member.name, member.name, title,
      newName => call('/proxy/api/clients', { action: 'rename', name: member.name, new_name: newName }), true))
    actions.append(
      iconButton(`${member.paused ? 'Resume' : 'Pause'} ${member.name}`, member.paused ? playIcon : pauseIcon, '', async () => {
        await call('/proxy/api/clients', { action: member.paused ? 'resume' : 'pause', name: member.name })
        await load()
      }),
      iconButton(`Show key for ${member.name}`, 'M15.75 5.25a3 3 0 0 1 3 3m3 0a6 6 0 0 1-7.029 5.912c-.563-.097-1.159.026-1.563.43L10.5 16.5H8.25v2.25H6V21H3v-3l6.908-6.908c.404-.404.527-1 .43-1.563A6 6 0 1 1 21.75 8.25Z', '',
        async () => showPrompt(member.name, (await call('/proxy/api/clients', { action: 'show', name: member.name })).prompt)),
      iconButton(`Rotate key for ${member.name}`, 'M20 7v5h-5M4 17v-5h5M5.5 8a7 7 0 0 1 11.5-3L20 9M4 15l3 4a7 7 0 0 0 11.5-3', '', async () => {
        if (!await ask(`Rotate ${member.name}'s key?`, 'The old key stops working immediately. Usage history is kept.', 'Rotate')) return
        const { prompt } = await call('/proxy/api/clients', { action: 'rotate', name: member.name })
        showPrompt(member.name, prompt)
      }),
      iconButton(`Revoke key for ${member.name}`, trashIcon, 'danger', async () => {
        if (!await ask(`Revoke ${member.name}'s key?`, 'Their setup stops working immediately.', 'Revoke', true)) return
        await call('/proxy/api/clients', { action: 'revoke', name: member.name })
        await load()
      }))
  }
  if (actions.childElementCount) title.append(actions)
  return memberHover(node, member.name)
}

const plusIcon = 'M12 5v14M5 12h14'
const pauseIcon = 'M9 5v14M15 5v14'
const playIcon = 'M7 4.5v15l12-7.5Z'
const calendarIcon ='M8 2v4M16 2v4M3 10h18M5 4h14a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2Z'
const trashIcon ='M4 7h16M10 3h4l2 4M6 7l1 14h10l1-14M10 11v6M14 11v6'
const gearIcon = 'M12.22 2h-.44a2 2 0 0 0-2 2v.18a2 2 0 0 1-1 1.73l-.43.25a2 2 0 0 1-2 0l-.15-.08a2 2 0 0 0-2.73.73l-.22.38a2 2 0 0 0 .73 2.73l.15.1a2 2 0 0 1 1 1.72v.51a2 2 0 0 1-1 1.74l-.15.09a2 2 0 0 0-.73 2.73l.22.38a2 2 0 0 0 2.73.73l.15-.08a2 2 0 0 1 2 0l.43.25a2 2 0 0 1 1 1.73V20a2 2 0 0 0 2 2h.44a2 2 0 0 0 2-2v-.18a2 2 0 0 1 1-1.73l.43-.25a2 2 0 0 1 2 0l.15.08a2 2 0 0 0 2.73-.73l.22-.39a2 2 0 0 0-.73-2.73l-.15-.08a2 2 0 0 1-1-1.74v-.5a2 2 0 0 1 1-1.74l.15-.09a2 2 0 0 0 .73-2.73l-.22-.38a2 2 0 0 0-2.73-.73l-.15.08a2 2 0 0 1-2 0l-.43-.25a2 2 0 0 1-1-1.73V4a2 2 0 0 0-2-2zM15 12a3 3 0 1 1-6 0 3 3 0 0 1 6 0Z'

function iconButton(label, path, className, run) {
  const node = button('', `icon-button ${className}`, run)
  setIcon(node, label, path)
  return node
}

function setIcon(node, label, path) {
  node.setAttribute('aria-label', label)
  node.innerHTML = `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="${path}"/></svg>`
}

// Posts an owner control's new state, reloads and keeps keyboard focus on the same control.
async function saveControl(control, path, body, revert) {
  // Read focus before disabling, which moves focus off the control.
  const focused = document.activeElement === control
  control.disabled = true
  try {
    await call(path, body)
    await load().catch(report)
    if (focused) document.querySelector(`[data-key="${CSS.escape(control.dataset.key)}"]`)?.focus()
  } catch (error) {
    revert()
    report(error)
  } finally {
    control.disabled = false
  }
}

function ownerSwitch(label, checked, key, path, body) {
  const toggle = element('input', 'switch')
  toggle.type = 'checkbox'
  toggle.checked = checked
  toggle.setAttribute('role', 'switch')
  toggle.setAttribute('aria-label', label)
  toggle.dataset.key = key
  toggle.addEventListener('change', () =>
    saveControl(toggle, path, body(toggle.checked), () => { toggle.checked = !toggle.checked }))
  return toggle
}

// The owner's switch for one model. Off blocks it for everyone and hides it from the model list.
function modelRow(model, showID = false) {
  const title = showID && model.name && model.name !== model.id
    ? element('span', 'setting-label', element('span', 'setting-name', model.name), element('span', 'setting-id muted', model.id))
    : element('span', 'setting-name', model.name || model.id)
  return element('label', model.enabled ? 'setting' : 'setting off', title,
    ownerSwitch(`Allow ${model.id}`, model.enabled, `model:${model.id}`, '/proxy/api/models', enabled => ({ id: model.id, enabled })))
}

const effortNames = { minimal: 'Minimal', low: 'Low', medium: 'Medium', high: 'High', xhigh: 'XHigh', max: 'Max' }

// Effort levels a provider allows. Requests at disabled efforts use the nearest allowed level below.
function effortChips(provider, options) {
  return options.efforts.map(({ level, enabled }) => {
    const node = element('button', enabled ? 'chip on' : 'chip', effortNames[level] || level)
    node.type = 'button'
    node.dataset.key = `option:${provider}:${level}`
    node.setAttribute('aria-pressed', enabled)
    node.addEventListener('click', () => {
      node.classList.toggle('on')
      saveControl(node, '/proxy/api/options', { provider, setting: level, enabled: !enabled }, () => node.classList.toggle('on'))
    })
    return node
  })
}

function agyModelFamily(id) {
  const lower = id.toLowerCase()
  if (lower.startsWith('gemini-')) return 'Gemini'
  if (lower.startsWith('claude-')) return 'Claude'
  if (lower.startsWith('gpt-')) return 'GPT'
  return 'Other'
}

// Current models, then older versions behind a toggle, as T3 Code does. The toggle sits above the
// older models, so opening them never moves it.
function modelGroup(provider, models) {
  const counts = new Map()
  for (const model of models) {
    const label = model.name || model.id
    counts.set(label, (counts.get(label) || 0) + 1)
  }
  const rowFor = model => modelRow(model, (counts.get(model.name || model.id) || 0) > 1)
  const current = models.filter(model => !model.older)
  const panel = element('div', 'model-list')
  if (provider === 'antigravity') {
    const groups = new Map()
    for (const family of ['Gemini', 'Claude', 'GPT', 'Other']) groups.set(family, [])
    for (const model of current) groups.get(agyModelFamily(model.id)).push(model)
    const active = [...groups.entries()].filter(([, list]) => list.length)
    if (active.length > 1) {
      for (const [family, list] of active) {
        panel.append(element('h4', 'model-family', family), ...list.map(rowFor))
      }
    } else {
      panel.append(...current.map(rowFor))
    }
  } else {
    panel.append(...current.map(rowFor))
  }
  const legacy = models.filter(model => model.older)
  if (!legacy.length) return panel
  const on = legacy.filter(model => model.enabled).length
  const toggle = element('button', 'legacy-toggle', element('span', '', 'Older models'),
    element('span', 'muted', on ? `${on} of ${legacy.length} on` : `${legacy.length}`))
  toggle.type = 'button'
  toggle.insertAdjacentHTML('beforeend', '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="m9 6 6 6-6 6"/></svg>')
  const fold = element('div', 'legacy-fold', element('div', '', element('div', 'model-list', ...legacy.map(rowFor))))
  // Toggled in place rather than re-rendered, so the older models fold open.
  const show = open => {
    panel.classList.toggle('legacy-open', open)
    toggle.setAttribute('aria-expanded', open)
    fold.inert = !open
  }
  toggle.addEventListener('click', () => {
    const open = !view.legacyOpen.has(provider)
    view.legacyOpen[open ? 'add' : 'delete'](provider)
    show(open)
  })
  show(view.legacyOpen.has(provider))
  panel.append(toggle, fold)
  return panel
}

// Fills the settings popover for the provider whose gear opened it, anchored to that gear.
function fillSettings() {
  const panel = $('#provider-settings')
  const name = view.data?.role === 'owner' ? view.settingsFor : null
  for (const gear of document.querySelectorAll('.settings-gear')) {
    gear.classList.toggle('open', gear.dataset.provider === name)
    // Closing keeps the last anchor, so the popover fades out in place instead of jumping to the corner.
    if (name) gear.style.anchorName = gear.dataset.provider === name ? '--settings' : ''
  }
  if (!name) {
    if (panel.matches(':popover-open')) panel.hidePopover()
    return
  }
  const options = view.data.options?.[name]
  const models = new Map()
  for (const model of view.data.models || []) {
    const group = model.provider === 'gemini' ? 'antigravity' : model.provider
    if (group === name && (!models.has(model.id) || model.enabled)) models.set(model.id, model)
  }
  panel.replaceChildren(...(options ? [
    element('section', 'setting-group', element('h3', '', 'Reasoning effort'), element('div', 'segments', ...effortChips(name, options))),
    element('section', 'setting-group', element('label', options.fast ? 'setting' : 'setting off', element('span', 'setting-name', 'Fast mode'),
      ownerSwitch(`Allow fast mode on ${names[name]}`, options.fast, `option:${name}:fast`, '/proxy/api/options', enabled => ({ provider: name, setting: 'fast', enabled }))))] : []),
    element('section', 'setting-group', element('h3', '', 'Models'), modelGroup(name, [...models.values()])))
}

// Entrance animations play on first load and on filter changes, not on the minute refresh.
function enter(node) {
  node.classList.add('enter')
  clearTimeout(node.entering)
  node.entering = setTimeout(() => node.classList.remove('enter'), 1200)
}

function render() {
  hideTip()
  if (!view.shown) enter($('.board'))
  view.shown = true
  const { accounts, role } = view.data
  const owner = role === 'owner'
  const checked = Math.max(...accounts.map(account => account.checked_at ? Date.parse(account.checked_at) : 0))
  $('#updated').textContent = checked > 0 ? `Limits checked ${ago(checked / 1000)}` : ''
  const byProvider = provider => accounts.filter(account => account.provider === provider)
  $('#providers').replaceChildren(...Object.keys(names).map((name, index) => provider(name, byProvider(name), owner, index === 0)))
  drawPool()
  drawChart()
  drawMembers()
  if (!owner) view.editing = false
  $('#manage').hidden = !owner
  $('#manage').classList.toggle('open', owner && view.editing)
  $('#manage').setAttribute('aria-pressed', owner && view.editing)
  $('#add-member').hidden = !owner
  fillSettings()
  anchorJoin()
  if (!owner && $('#add').matches(':popover-open')) $('#add').hidePopover()
  if (owner) {
    setLoginOpen(false)
    $('#admin').removeAttribute('aria-expanded')
  } else $('#admin').setAttribute('aria-expanded', $('#login').classList.contains('open'))
  setIcon($('#admin'), owner ? 'Sign out' : 'Sign in', owner
    ? 'M9 5H5v14h4m5-14 7 7-7 7M21 12H9'
    : 'M20 21v-2a7 7 0 0 0-14 0v2M12 3a4 4 0 1 0 0 8 4 4 0 0 0 0-8Z')
}

// Makes a provider's add button, or an account's sign-in badge, open the sign-in popover beneath it. Each button keeps
// its own sign-in, so switching between them neither restarts nor mixes up sessions.
function joinTrigger(node, provider, id = '') {
  const key = `${provider}:${id}`
  node.type = 'button'
  node.dataset.join = key
  node.popoverTargetElement = $('#join')
  node.addEventListener('click', () => {
    const popover = $('#join')
    node.popoverTargetAction = view.joining?.key === key && popover.matches(':popover-open') ? 'hide' : 'show'
    if (node.popoverTargetAction === 'hide') return
    let joining = view.joins.get(key)
    // A sign-in session lasts five minutes, so reopening soon after keeps the same one.
    if (!joining || Date.now() - joining.started > 270000) {
      const note = element('p', 'join-status', 'Starting sign-in…')
      note.setAttribute('role', 'status')
      joining = { key, provider, id, started: Date.now(), panel: element('div', null, note) }
      view.joins.set(key, joining)
      startJoin(joining, note)
    }
    view.joining = joining
    popover.replaceChildren(joining.panel)
    anchorJoin()
  })
  return node
}

async function startJoin(joining, note) {
  try {
    const { session, url } = await call('/proxy/api/join/start', { provider: joining.provider, ...(joining.id && { id: joining.id }) }, '')
    Object.assign(joining, { session, url })
    joining.panel.replaceChildren(joinForm(joining))
  } catch (error) {
    if (view.joins.get(joining.key) === joining) view.joins.delete(joining.key)
    note.textContent = error.message
    note.classList.add('bad')
  }
}

// The sign-in steps for a new account, or for one whose login expired. Sign-in runs on the server, so it works without
// a key or port forwarding.
function joinForm(joining) {
  const link = element('a', 'join-link', `Open ${names[joining.provider]} sign-in ↗`)
  link.href = joining.url
  link.target = '_blank'
  link.rel = 'noopener noreferrer'
  const field = element('input')
  field.spellcheck = false
  field.autocomplete = 'off'
  field.placeholder = 'Final page address or code'
  field.setAttribute('aria-label', 'Callback URL or authorization code')
  const note = element('p', 'join-status', '')
  note.setAttribute('role', 'status')
  const form = element('form', 'join-form', element('h3', '', joining.id ? `Sign in to this ${names[joining.provider]} account again` : `Add a ${names[joining.provider]} account`), link,
    element('p', 'muted', `${joining.id ? 'Use the same account. ' : ''}After signing in, paste the final page's address here, even if it fails to load, or the code ${names[joining.provider]} shows. Press Enter within five minutes.`),
    field, note)
  form.addEventListener('submit', async event => {
    event.preventDefault()
    field.disabled = true
    note.classList.remove('bad')
    let result
    try {
      await call('/proxy/api/join/complete', { callback: field.value }, joining.session)
      note.textContent = 'Completing sign-in…'
      for (const deadline = performance.now() + 60000; ;) {
        if (performance.now() > deadline) throw new Error('Sign-in is taking longer than expected. Start again if it does not complete.')
        await new Promise(resolve => setTimeout(resolve, 2000))
        result = await call('/proxy/api/join/status', {}, joining.session)
        if (result.status === 'error') {
          // The server has ended this sign-in, so only a new one from the button can continue.
          if (view.joins.get(joining.key) === joining) view.joins.delete(joining.key)
          throw new Error(result.error)
        }
        if (result.status === 'ok') break
      }
    } catch (error) {
      note.textContent = error.message
      note.classList.add('bad')
      if (view.joins.get(joining.key) === joining) {
        field.disabled = false
        field.focus()
      }
      return
    }
    if (result.email) sessionStorage.setItem(`enrolled:${result.id}`, result.email)
    if (view.joins.get(joining.key) === joining) view.joins.delete(joining.key)
    if (view.joining === joining) {
      const popover = $('#join')
      if (popover.matches(':popover-open')) popover.hidePopover()
      view.joining = null
      popover.replaceChildren()
    }
    status.textContent = joining.id ? 'Account signed in again.' : 'Account connected. Shared traffic may incur charges if paid extra usage is on.'
    await load().catch(report)
  })
  return form
}

// Keeps the join popover anchored to the button that opened it, and closes it when a render removes that button.
function anchorJoin() {
  if (!view.joining) return
  let found = false
  for (const node of document.querySelectorAll('[data-join]')) {
    const match = node.dataset.join === view.joining.key
    node.style.anchorName = match ? '--join' : ''
    found ||= match
  }
  if (!found && $('#join').matches(':popover-open')) $('#join').hidePopover()
}

// A styled stand-in for confirm(). Resolves true only when the action button is pressed.
function ask(title, text, action, danger = false) {
  const dialog = $('#ask')
  $('#ask-title').textContent = title
  $('#ask-text').replaceChildren(text)
  $('#ask-ok').textContent = action
  $('#ask-ok').className = danger ? 'danger-fill' : 'primary'
  dialog.returnValue = ''
  dialog.showModal()
  $('#ask-cancel').focus()
  return new Promise(resolve => dialog.addEventListener('close', () => resolve(dialog.returnValue === 'ok'), { once: true }))
}

function showPrompt(name, text) {
  $('#prompt-title').textContent = `Setup for ${name}`
  $('#prompt').value = text
  if (!$('#created').open) $('#created').showModal()
}

// The owner's reading of a member's conversations. A conversation reads as one thread, as in T3 Code: the user's
// bubbles, the assistant's replies and folded work rows between them. Each list loads its next page as its end
// scrolls into view. next is null before the first page and '' after the last.
const prompts = { member: null, conversation: null, next: null, loading: false, ticket: 0, urls: [], saved: null, calls: new Map(), group: null, started: 0 }
const promptsIcon = 'M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2Z'
const stamp = new Intl.DateTimeFormat('en-US', { month: 'short', day: 'numeric', hour: 'numeric', minute: '2-digit' })

function resetPrompts(title, back) {
  prompts.ticket++
  childPages.disconnect()
  messageSizes.disconnect()
  for (const url of prompts.urls) URL.revokeObjectURL(url)
  prompts.urls = []
  prompts.loading = false
  prompts.next = null
  prompts.calls = new Map()
  prompts.group = null
  prompts.started = 0
  $('#prompts-title').textContent = title
  $('#prompts-back').hidden = !back
  $('#prompts-list').classList.toggle('thread', back)
  $('#prompts-list').replaceChildren()
  $('#prompts-list').scrollTop = 0
}

function openPrompts(member) {
  prompts.member = member
  prompts.conversation = prompts.saved = null
  resetPrompts(member.name, false)
  if (!$('#prompts').open) $('#prompts').showModal()
  loadPrompts()
}

async function loadPrompts() {
  if (prompts.loading || prompts.next === '') return
  prompts.loading = true
  const ticket = prompts.ticket
  const list = $('#prompts-list')
  try {
    const thread = prompts.conversation
    const cursor = prompts.next ? `&${thread ? 'after' : 'before'}=${prompts.next}` : ''
    const data = await call(thread
      ? `/proxy/api/prompts/transcript?conversation=${thread.id}${cursor}`
      : `/proxy/api/prompts?member=${prompts.member.id}${cursor}`)
    if (ticket !== prompts.ticket) return
    prompts.next = data.next
    if (thread) {
      if (!list.childElementCount) appendChildren(list, thread)
      for (const item of data.items) showItem(prompts, list, item)
    } else list.append(...data.conversations.map(conversationRow))
    if (!list.childElementCount) list.append(element('p', 'muted prompts-note', 'No prompts yet'))
  } catch (error) {
    if (ticket !== prompts.ticket) return
    prompts.next = ''
    list.append(element('p', 'muted prompts-note', error.message))
  } finally {
    if (ticket === prompts.ticket) prompts.loading = false
  }
  // A short page on a tall screen leaves the end in view, so the next one loads at once.
  if (ticket === prompts.ticket) loadMorePrompts()
}

function loadMorePrompts() {
  const list = $('#prompts-list')
  if (list.scrollTop + list.clientHeight > list.scrollHeight - 800) loadPrompts()
}

function conversationRow(item) {
  const title = item.title.replace(/!\[[^\]]*\]\(t3-context:[^)]*\)/g, '').replace(/\[([^\]]+)\]\([^)]+\)/g, '$1')
    .replaceAll('`', '').trim() || 'Untitled'
  const project = item.project || item.app
  const badge = element('span', 'conversation-badge', project.slice(0, 2).toUpperCase())
  badge.setAttribute('aria-hidden', 'true')
  badge.style.setProperty('--hue', [...project.toLowerCase()].reduce((h, c) => (h * 31 + c.codePointAt(0)) % 360, 0))
  const logo = element('span', 'conversation-logo')
  const provider = { Codex: 'codex', 'Claude Code': 'claude', Antigravity: 'antigravity' }[item.app]
  if (provider) logo.innerHTML = icons[provider]
  const time = ago(item.updated / 1000).replace(/ ago$/, '')
  const row = element('button', 'conversation', badge, element('span', 'conversation-title', title),
    element('span', 'muted', time), element('span', 'conversation-meta muted', project), logo)
  row.title = [title, item.app, modelName(item.model), plural(item.prompts, 'prompt')].join('\n')
  row.type = 'button'
  row.addEventListener('click', () => {
    const list = $('#prompts-list')
    prompts.saved = { nodes: [...list.children], scroll: list.scrollTop, next: prompts.next }
    prompts.conversation = item
    resetPrompts(title, true)
    loadPrompts()
  })
  return row
}

// Long tool input and output show their start, with the rest a click away.
function clipped(text, limit = 3000) {
  const pre = element('pre', 'work-pre', text.length > limit ? `${text.slice(0, limit)}…` : text)
  if (text.length <= limit) return pre
  const more = button('Show all', 'show-all', () => {
    pre.textContent = text
    more.remove()
  })
  return element('div', '', pre, more)
}

const photo = $('#photo')
const preview = photo.querySelector('img')
let photoSource

function showPhoto(thumbnail) {
  photoSource = thumbnail
  photo.classList.remove('zoomed')
  preview.src = thumbnail.querySelector('img').src
  if (!photo.open) photo.showModal()
  photo.scrollTo(0, 0)
}

function movePhoto(step) {
  const images = [...photoSource.parentElement.querySelectorAll('.part-image:enabled')]
  if (images.length) showPhoto(images[(images.indexOf(photoSource) + step + images.length) % images.length])
}

preview.addEventListener('click', event => {
  const bounds = preview.getBoundingClientRect()
  if (photo.classList.toggle('zoomed')) {
    photo.scrollTo(
      (event.clientX - bounds.left) / bounds.width * preview.width - photo.clientWidth / 2,
      (event.clientY - bounds.top) / bounds.height * preview.height - photo.clientHeight / 2)
  }
})
photo.addEventListener('close', () => {
  preview.removeAttribute('src')
  photoSource = null
})
photo.addEventListener('keydown', event => {
  if (event.key === 'Escape') photo.close()
  else if (event.key === 'ArrowLeft') movePhoto(-1)
  else if (event.key === 'ArrowRight') movePhoto(1)
  else return
  event.preventDefault()
})

function gallery(images) {
  if (!images?.length) return null
  return element('div', 'gallery', ...images.map(imageView))
}

// Images load as they near the view, so those in folded rows wait until the row opens.
const imageLoads = new IntersectionObserver(entries => {
  for (const entry of entries) {
    if (!entry.isIntersecting) continue
    imageLoads.unobserve(entry.target)
    entry.target.load()
  }
}, { root: $('#prompts-list'), rootMargin: '400px' })

function imageView(hash, index) {
  const image = element('img')
  image.alt = 'Image'
  const thumbnail = element('button', 'part-image', image)
  thumbnail.type = 'button'
  thumbnail.addEventListener('click', () => showPhoto(thumbnail))
  thumbnail.setAttribute('aria-label', `Enlarge image ${index + 1}`)
  thumbnail.disabled = true
  image.onload = () => { thumbnail.disabled = false }
  image.onerror = () => thumbnail.replaceWith(element('span', 'muted', '[image unavailable]'))
  thumbnail.load = () => fetch(`/proxy/api/prompts/image?hash=${hash}`, { headers: { Authorization: `Bearer ${view.key}` } })
    .then(response => response.ok ? response.blob() : Promise.reject(new Error()))
    .then(blob => {
      if (!image.isConnected) return
      const url = URL.createObjectURL(blob)
      prompts.urls.push(url)
      image.src = url
    })
    .catch(image.onerror)
  imageLoads.observe(thumbnail)
  return thumbnail
}

// Inline markdown: code, bold, italics and http(s) links. Text only ever becomes text nodes.
const inlinePattern = /(`+)([^`]|[^`][\s\S]*?[^`])\1(?!`)|\*\*(\S[\s\S]*?)\*\*|(?<!\w)__(\S[\s\S]*?)__(?!\w)|(?<![\w*])\*(\S[^*]*?)\*(?![\w*])|(?<!\w)_(\S[^_]*?)_(?!\w)|\[([^\]\n]+)\]\(([^\s)]+)\)|(https?:\/\/[^\s<>()]*[^\s<>().,;:!?'"])/g
function inline(text) {
  const out = document.createDocumentFragment()
  let index = 0
  for (const match of text.matchAll(inlinePattern)) {
    out.append(text.slice(index, match.index))
    const [, , code, bold, underline, italic, underscore, label, href, bare] = match
    if (code !== undefined) out.append(element('code', '', code))
    else if (bold ?? underline) out.append(element('strong', '', inline(bold ?? underline)))
    else if (italic ?? underscore) out.append(element('em', '', inline(italic ?? underscore)))
    else if (href === 't3-context://image') out.append(element('span', 'image-ref', label))
    // Links to files on the member's machine show as their name.
    else if (label && !/^https?:\/\//.test(href)) out.append(element('code', '', label))
    else {
      const link = element('a', '', label ? inline(label) : bare)
      link.href = href || bare
      link.target = '_blank'
      link.rel = 'noopener noreferrer'
      out.append(link)
    }
    index = match.index + match[0].length
  }
  out.append(text.slice(index))
  return out
}

// Block markdown: paragraphs, headings, lists, quotes, tables, rules and fenced code.
function markdown(text) {
  const out = document.createDocumentFragment()
  const lines = text.replace(/\r\n?/g, '\n').split('\n')
  const paragraph = []
  const flush = () => {
    if (paragraph.length) out.append(element('p', '', inline(paragraph.join('\n'))))
    paragraph.length = 0
  }
  const cells = line => line.trim().replace(/^\||\|$/g, '').split('|').map(cell => cell.trim())
  const marker = /^(\s*)([-*+]|\d+[.)])\s+(.*)$/
  let i = 0
  while (i < lines.length) {
    const line = lines[i]
    let match
    if ((match = line.match(/^\s*(`{3,}|~{3,})/))) {
      flush()
      const code = []
      for (i++; i < lines.length && !lines[i].trimStart().startsWith(match[1]); i++) code.push(lines[i])
      i++
      out.append(element('pre', 'md-code', element('code', '', code.join('\n'))))
    } else if ((match = line.match(/^(#{1,6})\s+(.*?)\s*#*$/))) {
      flush()
      out.append(element('div', `md-heading md-h${match[1].length}`, inline(match[2])))
      i++
    } else if (/^\s*([-*_])(\s*\1){2,}\s*$/.test(line)) {
      flush()
      out.append(element('hr'))
      i++
    } else if (/^\s*>/.test(line)) {
      flush()
      const quote = []
      for (; i < lines.length && /^\s*>/.test(lines[i]); i++) quote.push(lines[i].replace(/^\s*>\s?/, ''))
      out.append(element('blockquote', '', markdown(quote.join('\n'))))
    } else if (line.includes('|') && /^\s*\|?\s*:?-{2,}:?\s*(\|\s*:?-{2,}:?\s*)*\|?\s*$/.test(lines[i + 1] || '')) {
      flush()
      const table = element('table', 'md-table', element('thead', '', element('tr', '', ...cells(line).map(cell => element('th', '', inline(cell))))))
      const body = element('tbody')
      for (i += 2; i < lines.length && lines[i].includes('|') && lines[i].trim(); i++) {
        body.append(element('tr', '', ...cells(lines[i]).map(cell => element('td', '', inline(cell)))))
      }
      table.append(body)
      out.append(element('div', 'md-scroll', table))
    } else if ((match = line.match(marker))) {
      flush()
      const indent = match[1].length
      const ordered = /\d/.test(match[2])
      const list = element(ordered ? 'ol' : 'ul')
      if (ordered && parseInt(match[2]) !== 1) list.start = parseInt(match[2])
      const items = []
      while (i < lines.length) {
        const item = lines[i].match(marker)
        if (item && item[1].length <= indent + 1 && /\d/.test(item[2]) === ordered) {
          items.push([item[3]])
        } else if (items.length && lines[i].trim() && /^\s/.test(lines[i]) && lines[i].search(/\S/) > indent) {
          items.at(-1).push(lines[i].slice(Math.min(lines[i].search(/\S/), indent + 2)))
        } else if (items.length && !lines[i].trim() && marker.test(lines[i + 1] || '') && (lines[i + 1] || '').search(/\S/) <= indent + 1) {
          // A blank line between items keeps the list going.
        } else break
        i++
      }
      for (const item of items) list.append(element('li', '', markdown(item.join('\n'))))
      out.append(list)
    } else if (!line.trim()) {
      flush()
      i++
    } else {
      paragraph.push(line)
      i++
    }
  }
  flush()
  return out
}

// Work rows fold their input and output. A result finds its call's row by ID. A body given as a function is built
// when the row first opens.
function workRow(label, target, mono, body) {
  const details = element('details', 'work', element('summary', '',
    element('span', 'work-verb', label), target ? element(mono ? 'code' : 'span', 'work-target', target) : null))
  details.body = element('div', 'work-body')
  details.append(details.body)
  if (typeof body !== 'function') details.body.append(...[body].flat().filter(Boolean))
  else details.addEventListener('toggle', () => {
    if (!details.open || !body) return
    details.body.prepend(body())
    body = null
  })
  return details
}

function duration(seconds) {
  if (seconds < 60) return `${seconds}s`
  if (seconds < 3600) return `${Math.floor(seconds / 60)}m${seconds % 60 ? ` ${seconds % 60}s` : ''}`
  return `${Math.floor(seconds / 3600)}h ${Math.round(seconds % 3600 / 60)}m`
}

// A closed branch only holds its label. Load its transcript as the reader scrolls.
const childPages = new IntersectionObserver(entries => {
  for (const entry of entries) {
    if (entry.isIntersecting) entry.target.loadPage()
  }
}, { root: $('#prompts-list'), rootMargin: '400px' })

function appendChildren(list, thread) {
  if (!thread.children?.length) return
  const searches = thread.children.filter(child => child.search).length
  const earlier = thread.children.filter(child => child.earlier).length
  const agents = thread.children.length - searches - earlier
  const label = [earlier && plural(earlier, 'earlier session'), agents && plural(agents, 'subagent'), searches && (searches === 1 ? '1 search' : `${searches} searches`)].filter(Boolean)
  const group = workRow(label.join(', '))
  list.append(group)
  for (const child of thread.children) {
    const row = child.earlier ? workRow(modelName(child.model), ago(child.updated / 1000))
      : workRow(child.search ? 'Search' : modelName(child.model) || 'Subagent', child.title, false)
    const body = row.body
    body.classList.add('branch')
    const state = { calls: new Map() }
    const end = element('div', 'muted', 'Loading…')
    let cursor = ''
    end.loadPage = async () => {
      childPages.unobserve(end)
      if (!end.isConnected) return
      try {
        const data = await call(`/proxy/api/prompts/transcript?conversation=${child.id}&after=${cursor || 0}`)
        if (!end.isConnected) return
        end.remove()
        for (const item of data.items) showItem(state, body, item)
        cursor = data.next
        if (cursor) {
          body.append(end)
          childPages.observe(end)
        }
      } catch (error) {
        end.replaceChildren(button('Retry', 'show-all', end.loadPage), ' ', error.message)
      }
    }
    row.addEventListener('toggle', () => {
      if (!row.open || body.childElementCount) return
      appendChildren(body, child)
      body.append(end)
      childPages.observe(end)
    })
    group.body.append(row)
  }
}

// Keep the same disclosure as more pages of the turn arrive.
function addStep(state, list, row, at) {
  if (!state.group) {
    state.group = workRow('Worked')
    state.group.classList.add('steps')
    state.group.started = state.started || at
    list.append(state.group)
  }
  state.group.body.append(row)
  updateDuration(state.group, at)
}

function updateDuration(group, at) {
  if (!group || !at || !group.started) return
  const seconds = Math.floor((at - group.started) / 1000)
  if (seconds > 0) group.querySelector('.work-verb').textContent = `Worked for ${duration(seconds)}`
}

// Claude models read as their family and version, such as Opus 5.5. Others keep their ID.
const modelName = id => id.replace(/^claude-([a-z]+)-(\d+)-(\d+)(.*)$/, (_, family, major, minor, rest) =>
  `${family[0].toUpperCase()}${family.slice(1)} ${major}.${minor}${rest.replaceAll('-', ' ')}`)

// Measure the unclipped content so folding a message cannot change its own threshold.
const messageSizes = new ResizeObserver(entries => {
  const threshold = 22 * parseFloat(getComputedStyle(document.documentElement).fontSize)
  for (const { target, contentRect } of entries) {
    const bubble = target.closest('.bubble')
    bubble.classList.toggle('foldable', contentRect.height >= threshold)
  }
})

function userBubble(item) {
  const bubble = element('div', 'bubble')
  if (item.text) {
    const text = element('div', 'md', markdown(item.text))
    const toggle = element('button', 'fold', 'Show full message')
    toggle.type = 'button'
    toggle.setAttribute('aria-expanded', 'false')
    toggle.addEventListener('click', () => {
      const expanded = bubble.classList.toggle('expanded')
      toggle.textContent = expanded ? 'Show less' : 'Show full message'
      toggle.setAttribute('aria-expanded', String(expanded))
      if (!expanded) bubble.scrollIntoView({ block: 'nearest' })
    })
    bubble.append(element('div', 'message-body', text), toggle)
    messageSizes.observe(text)
  }
  if (item.chips?.length) bubble.append(element('div', 'attachments', ...item.chips.map(chip => element('span', 'attachment', chip))))
  return bubble.childElementCount ? bubble : null
}

function showItem(state, list, item) {
  switch (item.kind) {
    case 'setup': {
      const body = [...(item.system || []).map(text => clipped(text))]
      if (item.tools?.length) body.push(element('p', 'setup-tools muted', item.tools.join(', ')))
      list.append(workRow('Setup', '', false, body))
      state.group = null
      break
    }
    case 'user': {
      state.group = null
      state.started = item.at
      const from = item.from ? element('div', 'bubble-from muted', item.from) : null
      const turn = element('div', 'user-turn', from, gallery(item.images), userBubble(item))
      turn.title = stamp.format(item.at)
      list.append(turn)
      break
    }
    case 'commentary':
      addStep(state, list, element('div', 'commentary md', markdown(item.text)), item.at)
      break
    case 'assistant': {
      updateDuration(state.group, item.at)
      state.group = null
      state.started = 0
      const reply = element('div', 'reply', item.text ? element('div', 'md', markdown(item.text)) : null, gallery(item.images))
      if (item.model) reply.title = modelName(item.model)
      list.append(reply)
      break
    }
    case 'thought':
      addStep(state, list, workRow('Thought', '', false, () => element('div', 'md', markdown(item.text))), item.at)
      break
    case 'work': {
      const row = workRow(item.verb, item.target, item.mono, item.text ? clipped(item.text) : null)
      if (item.id) state.calls.set(item.id, row)
      addStep(state, list, row, item.at)
      break
    }
    case 'result': {
      const row = state.calls.get(item.id)
      state.calls.delete(item.id)
      const output = [item.text ? clipped(item.text) : null, gallery(item.images)].filter(Boolean)
      if (row) row.body.append(...output.map(node => { node.classList.add('work-output'); return node }))
      else addStep(state, list, workRow('Output', '', false, output), item.at)
      break
    }
    case 'error':
      state.group = null
      state.started = 0
      list.append(element('pre', 'part-error', item.text))
      break
  }
}

$('#prompts-list').addEventListener('scroll', loadMorePrompts, { passive: true })
setIcon($('#prompts-back'), 'Back', 'M15 18 9 12l6-6')
$('#prompts-back').addEventListener('click', () => {
  const saved = prompts.saved
  prompts.conversation = prompts.saved = null
  resetPrompts(prompts.member.name, false)
  $('#prompts-list').replaceChildren(...saved.nodes)
  prompts.next = saved.next
  $('#prompts-list').scrollTop = saved.scroll
})
$('#prompts').addEventListener('close', () => resetPrompts('', false))

const tip = $('#tip')
let tipTarget = null
let hiding = 0
let opening = 0
let closed = 0
function hideTip() {
  clearTimeout(hiding)
  clearTimeout(opening)
  if (tip.matches(':popover-open')) { tip.hidePopover(); closed = performance.now() }
  tipTarget = null
}
function showTip(target) {
  clearTimeout(hiding)
  clearTimeout(opening)
  if ($('#login').classList.contains('open')) return
  if (target === tipTarget) return
  const content = target.tip ? target.tip() : target.dataset.tip
  if (!content || !content.length) return hideTip()
  tipTarget = target
  tip.replaceChildren(...[content].flat())
  tip.hidden = false
  if (!tip.matches(':popover-open')) tip.showPopover()
  tip.classList.remove('below')
  const box = target.getBoundingClientRect()
  const width = tip.offsetWidth
  const height = tip.offsetHeight
  const centre = box.left + box.width / 2
  const x = Math.min(Math.max(centre - width / 2, 8), innerWidth - width - 8)
  const below = (target.matches('.icon-button') && box.bottom + height + 12 < innerHeight) || box.top - height - 12 < 8
  const y = below ? box.bottom + 12 : box.top - height - 12
  tip.classList.toggle('below', below)
  tip.style.left = `${x}px`
  tip.style.top = `${y}px`
  tip.style.setProperty('--ax', `${Math.min(Math.max(centre - x, 10), width - 10)}px`)
}
document.addEventListener('pointerover', event => {
  const target = event.target.closest?.('[data-tip]')
  // Tips wait for the pointer to rest, so sweeping across the page shows nothing. Once one is open, or just
  // closed, neighbours show at once.
  if (target && (tipTarget || performance.now() - closed < 300)) showTip(target)
  else if (target) { clearTimeout(opening); opening = setTimeout(() => showTip(target), 500) }
  else {
    clearTimeout(opening)
    // A short grace keeps the tip while the pointer crosses the gap between neighbours.
    if (tipTarget) { clearTimeout(hiding); hiding = setTimeout(hideTip, 120) }
  }
})
document.addEventListener('focusin', event => {
  const target = event.target.closest?.('[data-tip]')
  if (target && target.matches(':focus-visible')) showTip(target)
  else hideTip()
})
document.addEventListener('focusout', hideTip)
addEventListener('scroll', hideTip, { passive: true })



function setLoginOpen(open) {
  const login = $('#login')
  login.classList.toggle('open', open)
  $('#login-error').textContent = ''
  if (view.data?.role !== 'owner') $('#admin').setAttribute('aria-expanded', open)
  if (open) {
    hideTip()
    $('#key').focus()
  } else if (login.contains(document.activeElement)) $('#admin').focus()
}

$('#admin').addEventListener('click', () => {
  if (view.data?.role === 'owner') {
    sessionStorage.removeItem('adminKey')
    view.key = ''
    view.editing = false
    $('#created').close()
    $('#prompts').close()
    load().catch(report)
  } else setLoginOpen(!$('#login').classList.contains('open'))
})
document.addEventListener('click', event => {
  if ($('#login').classList.contains('open') && !$('#login').contains(event.target) && !$('#admin').contains(event.target)) setLoginOpen(false)
})
document.addEventListener('keydown', event => {
  if (event.key === 'Escape' && $('#login').classList.contains('open')) setLoginOpen(false)
})
const manageIcon = 'M4 21v-7M4 10V3M12 21v-9M12 8V3M20 21v-5M20 12V3M1 14h6M9 8h6M17 16h6'
setIcon($('#manage'), 'Manage accounts', manageIcon)
$('#manage').addEventListener('click', () => {
  view.editing = !view.editing
  render()
})
$('#provider-settings').addEventListener('toggle', event => {
  if (event.newState === 'open') return
  view.settingsFor = null
  fillSettings()
})
$('#login').addEventListener('submit', async event => {
  event.preventDefault()
  view.key = $('#key').value.trim()
  try {
    await load()
    sessionStorage.setItem('adminKey', view.key)
    setLoginOpen(false)
    $('#key').value = ''
  } catch (error) {
    view.key = ''
    $('#login-error').textContent = error.message
  }
})
// Maintenance checks limits every five minutes. Refresh checks each account now, at most once a minute.
$('#refresh').addEventListener('click', async () => {
  const node = $('#refresh')
  node.disabled = true
  await Promise.allSettled((view.data?.accounts || []).map(account => call('/proxy/api/refresh', { id: account.id }, '')))
  node.disabled = false
  load().catch(report)
})
$('#add').addEventListener('submit', async event => {
  event.preventDefault()
  const name = $('#name').value.trim()
  try {
    const data = await call('/proxy/api/clients', { action: 'add', name })
    $('#name').value = ''
    $('#add').hidePopover()
    showPrompt(name, data.prompt)
    await load()
  } catch (error) {
    report(error)
  }
})
setIcon($('#add-member'), 'Add member', plusIcon)
const copyIcon = 'M8 8V5a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v9a2 2 0 0 1-2 2h-3M5 8h9a2 2 0 0 1 2 2v9a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-9a2 2 0 0 1 2-2Z'
setIcon($('#copy'), 'Copy prompt', copyIcon)
$('#copy').addEventListener('click', async () => {
  await navigator.clipboard.writeText($('#prompt').value)
  setIcon($('#copy'), 'Copied', checkIcon)
  setTimeout(() => setIcon($('#copy'), 'Copy prompt', copyIcon), 1500)
})
$('#created').addEventListener('close', () => {
  $('#prompt').value = ''
})
for (const dialog of document.querySelectorAll('dialog')) {
  const outside = event => {
    if (dialog === photo) return event.target === photo
    const bounds = dialog.getBoundingClientRect()
    return event.target === dialog && (event.clientX < bounds.left || event.clientX > bounds.right || event.clientY < bounds.top || event.clientY > bounds.bottom)
  }
  // Only a click that starts and ends outside closes it, so a text selection dragged past the edge does not.
  let pressedOutside = false
  dialog.addEventListener('close', hideTip)
  dialog.addEventListener('pointerdown', event => { pressedOutside = outside(event) })
  dialog.addEventListener('pointerup', event => { if (!outside(event)) pressedOutside = false })
  dialog.addEventListener('click', event => {
    if (pressedOutside && outside(event)) dialog.close()
  })
}
$('#ask-ok').addEventListener('click', () => $('#ask').close('ok'))
$('#ask-cancel').addEventListener('click', () => $('#ask').close())
setIcon($('#refresh'), 'Refresh limits', 'M20 7v5h-5M4 17v-5h5M6 7a7 7 0 0 1 12-1l2 2M4 16l2 2a7 7 0 0 0 12-1')

// Reloading re-sorts each provider's accounts, so priority changes move rows up or down.
// Refreshing waits while a name is being edited or a popover is open, so typing and focus stay put.
// A refresh that succeeds also clears any earlier error or notice.
setInterval(() => {
  if (!document.hidden && !document.querySelector('.name-editor, .pop:popover-open, #login.open')) load().then(() => { status.textContent = '' }, report)
}, 60000)

load().catch(error => {
  // A rejected admin key falls back to the public view. Other failures keep it for the next refresh.
  if (!view.key || (error.status !== 401 && error.status !== 403)) return report(error)
  sessionStorage.removeItem('adminKey')
  view.key = ''
  load().catch(report)
})
