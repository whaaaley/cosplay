// A tool in memory for each hook, back ends for the to-do app and for notes behind them, and a person who reads the screen and presses what stands there.
import type { Act, Button, Cell, Event, Hooks, List, Load, Row, Screen, Switch, Window } from '../hooks/interface.ts'

type Todo = { id: string; inside: string; title: string; finished: boolean; note?: string | null }
export type Asked = { procedure: string; login: string | null; input: Readonly<Record<string, unknown>>; number?: string; after?: string }
// What goes wrong with the next request: it is done and the reply is lost, surely nothing is stored, or this comes back.
type Trouble = { lost: true } | { failed: true } | { reply: unknown }

const LIMIT = 100
const MAY: Record<string, boolean> = { mia: true, ana: true, ben: false }

// What every back end here has: who is signed in, what was asked, and what goes wrong. `answer` says what comes back to somebody who is signed in.
const desk = (answer: (request: Load | Act, login: string) => unknown) => {
  const asked: Asked[] = []
  const troubles = new Map<string, Trouble>()
  const held = new Map<string, Promise<void>>()
  const state: { login: string | null } = { login: 'mia' }

  const reply = async (request: Load | Act): Promise<unknown> => {
    const { procedure, input } = request
    const number = 'number' in request ? { number: request.number } : request.after === null ? {} : { after: request.after }
    asked.push({ procedure, login: state.login, input, ...number })
    const [trouble, waits] = [troubles.get(procedure), held.get(procedure)]
    troubles.delete(procedure)
    held.delete(procedure)
    if (trouble && 'failed' in trouble) return { answer: 'Failed' }
    const made = trouble && 'reply' in trouble ? trouble.reply : state.login === null ? { answer: 'SignedOut' } : answer(request, state.login)
    await waits
    if (trouble && 'lost' in trouble) throw new TypeError('the connection broke')
    return made
  }

  return {
    asked,
    reply,
    signIn: (login: string | null): void => { state.login = login },
    trouble: (procedure: string, kind: Trouble): void => { troubles.set(procedure, kind) },
    // Keeps the next reply of a procedure back until what it gives is called.
    hold: (procedure: string): (() => void) => {
      const { promise, resolve } = Promise.withResolvers<void>()
      held.set(procedure, promise)
      return resolve
    },
    of: (procedure: string): Asked[] => asked.filter((one) => one.procedure === procedure),
  }
}

// The back end of the to-do app. mia owns the lists, ana may edit them, and ben may read them.
export const backEnd = () => {
  const todos: Todo[] = []
  const done = new Set<string>()

  const list = (input: Load['input'], after: string | null, isFinished: boolean, login: string) => {
    const may = MAY[login]
    const all = todos.filter((todo) => may !== undefined && todo.inside === input.inside && (todo.finished || !isFinished))
    const start = after === null ? 0 : all.findIndex((todo) => todo.id === after) + 1
    const page = all.slice(start, start + LIMIT)
    const can = { edit: may ? ['title', 'finished'] : [], remove: may === true }
    return {
      answer: 'Worked',
      rows: page.map(({ id, title, finished, note = null }) => ({ id, title, finished, note, can })),
      next: start + LIMIT < all.length ? page.at(-1)?.id : null,
    }
  }

  // One request number writes once, as roleplay promises it.
  const write = (procedure: string, input: Act['input'], number: string, login: string) => {
    if (!MAY[login]) return { answer: 'Refused', reason: 'You can only read this.' }
    if (done.has(number)) return { answer: 'AlreadyDone', rows: [] }
    done.add(number)
    if (procedure === 'addTodo') {
      const made = { id: `made-${todos.length}`, title: String(input.title), finished: false }
      todos.unshift({ ...made, inside: String(input.inside), note: input.note as string | null | undefined })
      return { answer: 'Worked', ...made }
    }
    if (procedure === 'addMilk') {
      todos.unshift({ id: `made-${todos.length}`, inside: String(input.inside), title: 'Milk', finished: false })
      return { answer: 'Done' }
    }
    const at = todos.findIndex((todo) => todo.id === input.id)
    if (at < 0) return { answer: 'NotFound' }
    if (procedure === 'deleteTodo') todos.splice(at, 1)
    else todos[at].finished = input.finished === true
    return { answer: 'Done' }
  }

  return {
    ...desk((request, login) => 'number' in request ? write(request.procedure, request.input, request.number, login) : list(request.input, request.after, request.procedure === 'listFinished', login)),
    todos,
    put: (...titles: string[]): void => { for (const title of titles) todos.push({ id: `id-${title}`, inside: 'chores', title, finished: false }) },
  }
}

type Note = { id: string; title: string; remark: string | null }

// The back end of testdata/engine/note. All notes are mia's, and nobody else finds one.
export const notebook = () => {
  const notes: Note[] = []
  const can = { edit: ['title'], remove: false }

  const load = (procedure: string, found: Note | undefined): unknown => {
    if (procedure === 'listNotes') return { answer: 'Worked', rows: notes.map(({ id, title }) => ({ id, title, can })), next: null }
    if (found === undefined) return { answer: 'NotFound' }
    return procedure === 'getAuthor' ? { answer: 'Worked', name: 'Mia' } : { answer: 'Worked', ...found }
  }

  return {
    ...desk(({ procedure, input, ...rest }, login) => {
      const found = login === 'mia' ? notes.find((one) => one.id === input.id) : undefined
      if (!('number' in rest)) return load(procedure, found)
      if (found === undefined) return { answer: 'NotFound' }
      if (typeof input.newTitle === 'string') found.title = input.newTitle
      if (procedure === 'updateNote') found.remark = input.newRemark as string | null
      return { answer: 'Done' }
    }),
    notes,
    put: (...titles: string[]): void => { for (const title of titles) notes.push({ id: `id-${title}`, title, remark: null }) },
  }
}

// The addresses somebody was at, as a browser keeps them.
export const history = (first: string) => {
  const visited = [first]
  const watching = new Set<(address: string) => void>()
  const say = (): void => { for (const tell of watching) tell(visited.at(-1)!) }
  const go: Hooks['go'] = {
    open: (address) => { visited.push(address); say() },
    watch: (tell) => {
      watching.add(tell)
      tell(visited.at(-1)!)
      return () => void watching.delete(tell)
    },
  }
  return { go, visited, watching, back: (): void => { visited.pop(); say() } }
}

// Somebody in front of the screen. They know labels and never an id.
export const person = () => {
  const drawn: Screen[] = []
  let say: (event: Event) => void = () => { throw new Error('nothing is drawn yet') }
  const screen = (): Screen => drawn.at(-1)!
  const list = (at = 0): List => screen().things.filter((thing) => thing.kind === 'list')[at]
  const window = (): Window => {
    const { window } = screen()
    if (window === null) throw new Error('nothing is open')
    return window
  }
  const titleOf = (row: Row): string => row.cells.find((cell) => cell.kind === 'text')!.text
  const row = (title: string): Row => {
    const found = list().rows.find((one) => titleOf(one) === title)
    if (!found) throw new Error(`there is no row ${title}`)
    return found
  }
  const buttons = (): Button[] => {
    const { says, things, window } = screen()
    const again = [says?.again, ...(window ? [window.button, window.cancel, window.says?.again] : [])]
    const inThings = things.flatMap((thing) => thing.kind === 'button' ? [thing] : thing.kind === 'list' ? [thing.more, thing.says?.again] : [])
    return [...again, ...inThings].filter((one) => one !== null && one !== undefined)
  }
  const named = <T extends Button | Switch>(all: readonly (Cell | null | undefined)[], kind: T['kind'], label: string): T => {
    const found = all.filter((one): one is T => one?.kind === kind && (one as T).label === label)
    if (found.length !== 1) throw new Error(`${found.length} things are called ${label}`)
    return found[0]
  }
  const press = (button: Button): void => say({ kind: 'press', id: button.id })
  const inRow = (title: string, kind: 'button' | 'switch', label: string) => {
    const one = row(title)
    return named<Button | Switch>([...one.cells, one.says?.again], kind, label)
  }
  return {
    draw: ((next, tell) => { drawn.push(next); say = tell }) satisfies Hooks['draw'],
    drawn,
    screen,
    list,
    row,
    window,
    titles: (at = 0): string[] => list(at).rows.map(titleOf),
    // All that stands on the screen in words, from top to bottom, but for the lists.
    reads: (): string[] => screen().things.flatMap((thing) => thing.kind === 'list' ? [] : thing.kind === 'button' ? [`[${thing.label}]`] : thing.kind === 'says' ? [`(${thing.text})`] : [thing.text]),
    button: (label: string): Button => named<Button>(buttons(), 'button', label),
    press: (label: string): void => press(named<Button>(buttons(), 'button', label)),
    pressIn: (title: string, label: string): void => press(inRow(title, 'button', label) as Button),
    buttonIn: (title: string, label: string): Button => inRow(title, 'button', label) as Button,
    switchIn: (title: string): Switch => inRow(title, 'switch', 'Done') as Switch,
    turn: (title: string): void => {
      const one = inRow(title, 'switch', 'Done') as Switch
      say({ kind: 'turn', id: one.id, isOn: !one.isOn })
    },
    type: (label: string, text: string): void => {
      const field = window().fields.find((one) => one.label === label)!
      say({ kind: 'type', id: field.id, text })
    },
    leave: (): void => say({ kind: 'close', id: window().id }),
    say: (event: Event): void => say(event),
  }
}
