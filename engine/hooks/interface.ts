// What the driver asks of the tools. It names no framework and no library, and a tool decides nothing.
// Each promise here is one that the screens rest on, and ../tests/promises.ts holds every tool to it. docs/hooks.md says the same at length.

// Everything that can be pressed, turned or typed into has an id. It belongs to one visit: another login or another address gives every id anew.
export type Button = Readonly<{ kind: 'button'; id: string; label: string; isBusy: boolean }>
export type Switch = Readonly<{ kind: 'switch'; id: string; label: string; isOn: boolean; isBusy: boolean }>
export type Text = Readonly<{ kind: 'text'; text: string }>
// A sentence that tells how something stands, where that would be: that it loads, or why it can't be had.
export type Says = Readonly<{ kind: 'says'; text: string }>
// What stands in a cell where this person may not do what the others can.
export type Nothing = Readonly<{ kind: 'nothing' }>
export type Cell = Button | Switch | Text | Nothing

// A sentence, and the button that sends the same once more, where nobody knows whether it worked.
export type Said = Readonly<{ text: string; again: Button | null }>
export type Row = Readonly<{ id: string; says: Said | null; cells: readonly Cell[] }>
export type List = Readonly<{ kind: 'list'; id: string; says: Said | null; columns: readonly string[]; rows: readonly Row[]; more: Button | null }>

export type Field = Readonly<{ id: string; label: string; text: string; wrong: string | null }>
export type Window = Readonly<{ id: string; heading: string; isQuestion: boolean; fields: readonly Field[]; button: Button; cancel: Button; says: Said | null }>

export type Screen = Readonly<{ heading: string; says: Said | null; things: readonly (Button | List | Text | Says)[]; window: Window | null }>

// What somebody did. An id that isn't on the newest screen does nothing.
export type Event =
  | Readonly<{ kind: 'press' | 'close'; id: string }>
  | Readonly<{ kind: 'turn'; id: string; isOn: boolean }>
  | Readonly<{ kind: 'type'; id: string; text: string }>

export type Load = Readonly<{ domain: string; procedure: string; input: Readonly<Record<string, unknown>>; after: string | null }>
export type Act = Readonly<{ domain: string; procedure: string; input: Readonly<Record<string, unknown>>; number: string }>

export type Hooks = Readonly<{
  // Promise: what is seen is what the newest screen says, all of it and nothing else. `tell` is called once for each thing somebody did, and never without them.
  draw: (screen: Screen, tell: (event: Event) => void) => void
  // Promise: the reply is what the back end said to this request, asked now and as the person who is signed in. When there is none, it throws.
  load: (request: Load) => Promise<unknown>
  // Promise: the request is sent at most once for each call, with its number. What it gives is what the back end said.
  // `{ answer: 'Failed' }` means that surely nothing was stored. When nobody can tell, it throws.
  act: (request: Act) => Promise<unknown>
  go: Readonly<{
    // Promise: the address changes as it does by a link, so that going back works.
    open: (address: string) => void
    // Promise: it tells the address that is open at once, and again each time it changes, whoever changed it, until what it gives is called.
    watch: (tell: (address: string) => void) => () => void
  }>
}>
