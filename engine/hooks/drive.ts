// Carries what the engine decides to the hooks, and their answers back. It knows no program: all it needs stands in the file.
// It keeps what was loaded, typed and opened, and what of it stands on the screen is for the engine to say.
import { type Button, type Cell, type Does, type Form, type Lead, type Procedure, readFile, type Screen, type Thing, type Value } from './file.ts'
import type { Button as SeenButton, Cell as SeenCell, Event, Hooks, List, Row as SeenRow, Said, Says, Screen as Seen, Text, Window as SeenWindow } from './interface.ts'
import { safe, safeAsync } from './safe.ts'
import { FAILED, fits, measured, nobodyKnows, NOT_FOUND, type Page, REFUSED, type Reply, replyOf, type Row, type Scope, SIGNED_OUT, valueOf } from './values.ts'

type Calls = {
  stands: (at: number, edit: number, remove: number) => number
  listed: (hasCome: number, came: number, rows: number) => number
  pressed: (does: number, isBusy: number, fits: number) => number
  came: (at: number, came: number, isHere: number) => [number, number]
}

export type App = Readonly<{ login: (who: string | null) => void; stop: () => void }>

// The sentences that are the same in every program.
const LOADING = 'Loading'
const NO_PAGE = 'There is no such page.'
const NOT_OPENED = 'This page couldn’t be opened.'
const GONE = 'This isn’t there anymore.'
const NOT_THERE = 'This isn’t there, or you may not see it.'
const OUT = 'You are signed out.'
const UNSURE = 'We don’t know whether this worked.'

const PAGE = 65536

// What was loaded for one `load`: rows, or one thing. `turn` counts how often it was asked, so that only the newest reply counts, and until that came it `isAsking`.
type Listing = { turn: number; isAsking: boolean; hasCome: boolean; says: string | null; pages: Page[]; isMore: boolean; note: string | null }
type Opened = { id: string; form: Form; params: readonly unknown[]; typed: string[]; wrong: (string | null)[] }
// Where a press came from, which is where the answer to it is said.
type Source = Readonly<{ of: 'screen' } | { of: 'window'; window: Opened } | { of: 'row'; load: number; row: string }>
type Message = Readonly<{ slot: string; source: Source; procedure: Procedure; input: Readonly<Record<string, unknown>>; number: string; next: string | null; turned: boolean | null }>
// What is known of something that was pressed: whether it is being sent, what came of it, and the side a switch was turned to.
type Slot = { owner: string; isBusy: boolean; says: string | null; again: Message | null; turned: boolean | null }

const inputOf = ({ inputs }: Procedure, { args }: Pick<Does, 'args'>, scope: Scope): Record<string, unknown> => Object.fromEntries(inputs.map(({ name }, at) => [name, valueOf(args[at], scope)]))

const nothing: Scope = { params: [], row: [], typed: [], turned: null, loaded: [] }

// The places of what was loaded among these values.
const loadsIn = (values: readonly Value[]): number[] => values.flatMap(({ from, place }) => from === 4 ? [place] : [])
const needsOf = (thing: Thing): number[] => {
  if (thing.of === 'button') return loadsIn([...thing.does.args, ...(thing.does.next?.args ?? [])])
  return thing.of === 'value' ? loadsIn([thing.value]) : []
}

// The address without what stands behind it, and its parts.
const pathOf = (address: string): string => address.replace(/[?#].*$/s, '')
// Somebody can type half a sign, and then no address is meant.
const decoded = (part: string): string | null => safe(() => decodeURIComponent(part)).data

// What the address says of each parameter, or nothing when it is no address of this screen.
const paramsOf = ({ address, params }: Screen, path: string): unknown[] | null => {
  const pattern = address.map((part) => 'text' in part ? RegExp.escape(part.text) : '([^/]+)').join('')
  const found = new RegExp(`^${pattern}$`).exec(path)
  if (found === null) return null
  const values: unknown[] = []
  address.flatMap((part) => 'param' in part ? [part.param] : []).forEach((param, at) => { values[param] = decoded(found[at + 1]) })
  return params.every(({ type }, at) => values[at] !== undefined && fits(type, values[at])) ? values : null
}

export const start = (module: WebAssembly.Module, bytes: ArrayBuffer, hooks: Hooks, login: string | null): App => {
  const { procedures, screens, forms } = readFile(bytes)
  const { memory, ...engine } = new WebAssembly.Instance(module, {}).exports as unknown as Calls & { memory: WebAssembly.Memory }
  const missing = Math.ceil(bytes.byteLength / PAGE) - memory.buffer.byteLength / PAGE
  if (missing > 0) memory.grow(missing)
  new Uint8Array(memory.buffer).set(new Uint8Array(bytes))

  let who = login
  let path: string | null = null
  // Another login or another address is another visit, and nothing of the one before counts any more.
  let visit = 0
  let here: { screen: Screen; params: readonly unknown[]; listings: Listing[] } | null = null
  let says: string | null = null
  let window: Opened | null = null
  let windows = 0
  let slots = new Map<string, Slot>()
  let actions = new Map<string, (event: Event) => void>()
  let hasStopped = false
  // How many requests to write are under way, those of an earlier visit too.
  let sending = 0

  const slotOf = (id: string, owner: string): Slot => {
    const found = slots.get(id)
    if (found) return found
    const made: Slot = { owner, isBusy: false, says: null, again: null, turned: null }
    slots.set(id, made)
    return made
  }

  // --- what is asked, and what came of it

  const reply = async (procedure: Procedure, ask: () => Promise<unknown>): Promise<Reply> => {
    const { data, error } = await safeAsync(ask)
    return error ? nobodyKnows : replyOf(procedure, data) // the promise of both hooks: whoever throws doesn't know
  }

  const wordsOf = (said: number, { fails }: Procedure, { reason }: Reply, isLoad: boolean): string | null => {
    if (said === 0) return null
    const own = isLoad ? here?.screen.says.get(said) : undefined
    if (own !== undefined) return own
    if (said === NOT_FOUND) return isLoad ? NOT_THERE : GONE
    if (said === REFUSED) return reason
    if (said === SIGNED_OUT) return OUT
    return said === FAILED ? fails : UNSURE
  }

  const page = async ({ to, args }: Lead, after: string | null): Promise<{ page: Page | null; says: string | null }> => {
    const procedure = procedures[to]
    const input = inputOf(procedure, { args }, { ...nothing, params: here!.params })
    const got = await reply(procedure, () => hooks.load({ domain: procedure.domain, procedure: procedure.name, input, after }))
    const [said] = engine.came(procedure.way, got.came, 1)
    return { page: said === 0 ? got.page : null, says: wordsOf(said, procedure, got, true) }
  }

  // Asks for as many pages as are shown, so a longer list stays as long.
  const load = async (at: number): Promise<void> => {
    const { screen, listings } = here!
    const listing = listings[at]
    const turn = ++listing.turn
    const isOld = (): boolean => hasStopped || here?.listings !== listings || listing.turn !== turn
    const pages: Page[] = []
    for (let left = Math.max(1, listing.pages.length), after: string | null = null; left > 0; left--) {
      const got = await page(screen.loads[at], after)
      if (isOld()) return
      if (got.page === null) {
        Object.assign(listing, { isAsking: false, hasCome: true, says: got.says, pages: [], isMore: false })
        return render()
      }
      pages.push(got.page)
      after = got.page.next
      if (after === null) break
    }
    Object.assign(listing, { isAsking: false, hasCome: true, says: null, pages, isMore: false })
    // The rows say now what a switch was turned to.
    for (const slot of slots.values()) if (!slot.isBusy) slot.turned = null
    render()
  }

  const more = async (at: number): Promise<void> => {
    const { screen, listings } = here!
    const listing = listings[at] // one of an earlier visit is on no screen any more
    if (engine.pressed(0, Number(listing.isMore), 1) === 0) return
    quiet('')
    listing.isMore = true
    render()
    const { turn } = listing
    const got = await page(screen.loads[at], listing.pages.at(-1)!.next)
    if (hasStopped || listing.turn !== turn) return
    listing.isMore = false
    if (got.page === null) listing.note = got.says
    else listing.pages.push(got.page)
    render()
  }

  const again = (): void => here?.listings.forEach((_, at) => void load(at))

  // All that was loaded may be old now. The screen knows it before anybody can press something.
  const renew = (): void => {
    for (const listing of here?.listings ?? []) listing.isAsking = true
    render()
    again()
  }

  const say = (text: string | null, retry: Message | null, source: Source, slot: Slot): void => {
    if (source.of === 'window' && window !== source.window) says = text
    else if (source.of === 'row' && text === GONE) here!.listings[source.load].note = text
    else {
      slot.again = retry
      if (source.of === 'screen') says = text
      else slot.says = text
    }
  }

  const send = async (message: Message): Promise<void> => {
    const { procedure, input, number, source, next } = message
    const slot = slotOf(message.slot, source.of === 'row' ? source.row : source.of === 'window' ? source.window.id : '')
    quiet(slot.owner)
    Object.assign(slot, { isBusy: true, turned: message.turned })
    sending++
    render()
    const sentIn = visit
    const got = await reply(procedure, () => hooks.act({ domain: procedure.domain, procedure: procedure.name, input, number }))
    sending--
    if (hasStopped) return
    const isHere = visit === sentIn
    const [said, follows] = engine.came(procedure.way, got.came, Number(isHere))
    if (isHere) {
      slot.isBusy = false
      if (said !== 0) slot.turned = null
      say(wordsOf(said, procedure, got, false), (follows & 4) !== 0 ? message : null, source, slot)
      if ((follows & 1) !== 0 && source.of === 'window' && window === source.window) window = null
    }
    if ((follows & 2) !== 0) renew()
    else render()
    if ((follows & 1) !== 0 && next !== null) open(next)
  }

  // Whoever presses something has read what stood there.
  const quiet = (owner: string): void => {
    says = null
    for (const listing of here?.listings ?? []) listing.note = null
    for (const slot of slots.values()) if (slot.owner === owner) Object.assign(slot, { says: null, again: null })
  }

  // --- what a press does

  const addressOf = ({ to, args }: Lead, scope: Scope): string => screens[to].address.map((part) => 'text' in part ? part.text : encodeURIComponent(String(valueOf(args[part.param], scope)))).join('')

  const open = (address: string): void => {
    const { error } = safe(() => hooks.go.open(address))
    if (error === null) return
    says = NOT_OPENED
    render()
  }

  // A form that begins with stored values may not begin with old ones, or whoever saves it undoes what was just stored.
  const isOld = ({ kind, to, args }: Does, source: Source): boolean => {
    if (kind !== 1 || forms[to].fields.every(({ start }) => start === null)) return false
    const from = source.of === 'row' ? [source.load] : loadsIn(args)
    return sending > 0 || from.some((at) => here!.listings[at].isAsking)
  }

  const isResting = (id: string, does: Does, source: Source): boolean => (slots.get(id)?.isBusy ?? false) || isOld(does, source)

  const press = (id: string, does: Does, scope: Scope, source: Source, wrong: (string | null)[] = []): void => {
    const what = engine.pressed(does.kind, Number(isResting(id, does, source)), Number(wrong.every((one) => one === null)))
    if (what === 1 && source.of === 'window') {
      source.window.wrong = wrong
      render()
    }
    if (what === 2) {
      const procedure = procedures[does.to]
      const next = does.next === null ? null : addressOf(does.next, scope)
      void send({ slot: id, source, procedure, input: inputOf(procedure, does, scope), number: crypto.randomUUID(), next, turned: typeof scope.turned === 'boolean' ? scope.turned : null })
    }
    if (what === 3) {
      quiet('')
      const form = forms[does.to]
      const params = does.args.map((arg) => valueOf(arg, scope))
      const typed = form.fields.map(({ start }) => start === null ? '' : String(valueOf(start, { ...nothing, params }) ?? ''))
      window = { id: `${visit}/w${++windows}`, form, params, typed, wrong: [] }
      render()
    }
    if (what === 4) open(addressOf({ to: does.to, args: does.args }, scope))
  }

  const close = (): void => {
    window = null
    render()
  }

  // --- what stands on the screen

  const button = (id: string, label: string, isBusy: boolean, pressed: () => void): SeenButton => {
    actions.set(id, (event) => { if (event.kind === 'press') pressed() })
    return { kind: 'button', id, label, isBusy }
  }

  const doing = (id: string, { label, does }: Button, scope: Scope, source: Source): SeenButton => button(id, label, isResting(id, does, source), () => press(id, does, scope, source))

  const said = (text: string | null, id: string, retry: Message | null): Said | null => text === null ? null : { text, again: retry && button(`${id}/again`, 'Try again', false, () => void send(retry)) }

  // What was said about anything that belongs to this row, window or screen.
  const saidOf = (owner: string): Slot | undefined => slots.values().find((slot) => slot.owner === owner && (slot.says !== null || slot.again !== null))

  const cell = (id: string, one: Cell, row: Row, scope: Scope, source: Source): SeenCell => {
    if (one.of === 'column') return { kind: 'text', text: String(row.values[one.field] ?? '') }
    if (engine.stands(one.right, row.edit, row.remove) === 0) return { kind: 'nothing' }
    if (one.of === 'button') return doing(id, one, scope, source)
    const slot = slots.get(id)
    actions.set(id, (event) => { if (event.kind === 'turn') press(id, one.does, { ...scope, turned: event.isOn }, source) })
    return { kind: 'switch', id, label: one.label, isOn: slot?.turned ?? row.values[one.field] === true, isBusy: slot?.isBusy ?? false }
  }

  const items = (id: string, { load: at, empty, cells }: Extract<Thing, { of: 'items' }>): List => {
    const { params, listings } = here!
    const { hasCome, says: why, pages, isMore, note } = listings[at]
    const all = new Map(pages.flatMap(({ rows }) => rows).map((row) => [row.id, row]))
    const what = engine.listed(Number(hasCome), Number(why !== null), all.size)
    const rows = what === 3 ? [...all.values()] : []
    const seen = rows.map((row): SeenRow => {
      const own = `${id}/${encodeURIComponent(row.id)}`
      const scope = { ...nothing, params, row: row.values }
      const told = saidOf(own)
      return { id: own, says: said(told?.says ?? null, own, told?.again ?? null), cells: cells.map((one, place) => cell(`${own}/${place}`, one, row, scope, { of: 'row', load: at, row: own })) }
    })
    return {
      kind: 'list',
      id,
      says: said(note ?? [LOADING, why, empty, null][what], id, null),
      columns: rows.length === 0 ? [] : cells.map((one) => one.of === 'button' ? '' : one.label),
      rows: seen,
      more: what === 3 && pages.at(-1)!.next !== null ? button(`${id}/more`, 'Show more', isMore, () => void more(at)) : null,
    }
  }

  const windowOf = (opened: Opened): SeenWindow => {
    const { id, form, params, typed, wrong } = opened
    actions.set(id, (event) => { if (event.kind === 'close') close() })
    const sends = `${id}/send`
    const fields = form.fields.map(({ label }, at) => {
      const own = `${id}/${at}`
      actions.set(own, (event) => {
        if (event.kind !== 'type') return
        typed[at] = event.text
        wrong[at] = null
        render()
      })
      return { id: own, label, text: typed[at], wrong: wrong[at] ?? null }
    })
    const pressed = (): void => {
      const all = form.fields.map(({ type }, at) => measured(type, typed[at]))
      press(sends, form.button.does, { ...nothing, params, typed: all.map(({ value }) => value) }, { of: 'window', window: opened }, all.map((one) => one.wrong))
    }
    const told = saidOf(id)
    return {
      id,
      heading: form.heading,
      isQuestion: form.isQuestion,
      fields,
      button: button(sends, form.button.label, slots.get(sends)?.isBusy ?? false, pressed),
      cancel: button(`${id}/cancel`, 'Cancel', false, close),
      says: said(told?.says ?? null, id, told?.again ?? null),
    }
  }

  const seen = (): Seen => {
    if (here === null) return { heading: '', says: { text: NO_PAGE, again: null }, things: [], window: null }
    const { screen, params } = here
    // One thing that was loaded counts as one row.
    const whys = here.listings.map(({ hasCome, says: why }) => [LOADING, why ?? '', '', null][engine.listed(Number(hasCome), Number(why !== null), 1)])
    const scope = { ...nothing, params, loaded: here.listings.map(({ pages }) => pages.at(0)?.rows.at(0)?.values ?? null) }
    const told = new Set<number>()
    const things = screen.things.flatMap((thing, at): (SeenButton | List | Text | Says)[] => {
      const id = `${visit}/${at}`
      const missing = needsOf(thing).filter((load) => whys[load] !== null)
      if (missing.length > 0) {
        // Each says it once, where the first that needs it would be. Two that load at one place say so together.
        const untold = missing.filter((load) => !told.has(load))
        for (const load of untold) told.add(load)
        return [...new Set(untold.map((load) => whys[load]!))].map((text) => ({ kind: 'says', text }))
      }
      if (thing.of === 'items') return [items(id, thing)]
      if (thing.of === 'button') return [doing(id, thing, scope, { of: 'screen' })]
      return [{ kind: 'text', text: thing.of === 'text' ? thing.text : String(valueOf(thing.value, scope) ?? '') }]
    })
    return { heading: screen.heading, says: said(says, String(visit), saidOf('')?.again ?? null), things, window: window && windowOf(window) }
  }

  const tell = (event: Event): void => actions.get(event.id)?.(event)

  const render = (): void => {
    actions = new Map()
    const screen = seen()
    const { error } = safe(() => hooks.draw(screen, tell))
    // No screen could say it, so the page hears of it as of any other error.
    if (error) queueMicrotask(() => { throw error })
  }

  // --- visits

  const begin = (): void => {
    visit++
    slots = new Map()
    says = null
    window = null
    here = null
    for (const screen of screens) {
      const params = paramsOf(screen, path ?? '')
      if (params === null) continue
      here = { screen, params, listings: screen.loads.map(() => ({ turn: 0, isAsking: true, hasCome: false, says: null, pages: [], isMore: false, note: null })) }
      break
    }
    render()
    again()
  }

  const unwatch = hooks.go.watch((address) => {
    if (hasStopped || pathOf(address) === path) return
    path = pathOf(address)
    begin()
  })

  return Object.freeze({
    login: (next) => {
      if (hasStopped || next === who) return
      who = next
      begin()
    },
    stop: () => {
      hasStopped = true
      actions = new Map()
      unwatch()
    },
  })
}
