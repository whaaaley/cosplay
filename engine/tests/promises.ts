// Holds any tool to the promises in ../hooks/interface.ts. wardrobe runs these for each of its tools, and ./broken.ts shows that each fault is noticed.
import assert from 'node:assert/strict'
import type { Act, Event, Hooks, Load, Screen } from '../hooks/interface.ts'

// A place to draw on. `seen` reads what a person sees, and the others do what a person does, by the labels that stand there.
export type Stage = Readonly<{
  draw: Hooks['draw']
  seen: () => unknown | Promise<unknown>
  press: (label: string) => void | Promise<void>
  turn: (label: string) => void | Promise<void>
  type: (label: string, text: string) => void | Promise<void>
  leave: () => void | Promise<void>
}>

const button = (id: string, label: string, isBusy = false) => ({ kind: 'button', id, label, isBusy }) as const
const bare: Screen = { heading: 'To-dos', says: null, things: [], window: null }
const full: Screen = {
  heading: 'To-dos',
  says: { text: 'Somebody locked it.', again: null },
  things: [
    button('1/0', 'New to-do'),
    { kind: 'text', text: 'Only <i>you</i> see these.' },
    { kind: 'says', text: 'There is no such note.' },
    {
      kind: 'list', id: '1/1', says: { text: 'This may be old.', again: null }, columns: ['Done', 'To-do', ''], more: button('1/1/more', 'Show more'),
      rows: [
        { id: '1/1/a', says: { text: 'Nobody knows.', again: button('1/1/a/again', 'Try again') }, cells: [{ kind: 'switch', id: '1/1/a/0', label: 'Done', isOn: true, isBusy: false }, { kind: 'text', text: 'Milk' }, button('1/1/a/2', 'Delete')] },
        { id: '1/1/b', says: null, cells: [{ kind: 'nothing' }, { kind: 'text', text: '<b>Bread</b>' }, { kind: 'nothing' }] },
      ],
    },
  ],
  window: null,
}
const form = (text: string, wrong: string | null, isBusy: boolean): Screen => ({
  ...full,
  window: { id: '1/w1', heading: 'New to-do', isQuestion: false, fields: [{ id: '1/w1/0', label: 'Title', text, wrong }], button: button('1/w1/send', 'Add', isBusy), cancel: button('1/w1/cancel', 'Cancel'), says: null },
})
const question: Screen = { ...full, window: { id: '1/w2', heading: 'Delete this to-do?', isQuestion: true, fields: [], button: button('1/w2/send', 'Delete it'), cancel: button('1/w2/cancel', 'Cancel'), says: { text: 'It is gone.', again: null } } }

// What a person sees of a screen, in words. A stage reads the same from what its tool drew.
export const words = ({ heading, says, things, window }: Screen): unknown => {
  const of = (one: { label: string; isBusy: boolean }): string => one.isBusy ? `${one.label} (busy)` : one.label
  const said = (one: Screen['says']): string[] => one === null ? [] : [one.text, ...(one.again ? [of(one.again)] : [])]
  return {
    heading,
    says: said(says),
    things: things.map((thing) => thing.kind === 'button' ? of(thing) : thing.kind === 'text' ? { text: thing.text } : thing.kind === 'says' ? { says: thing.text } : {
      columns: thing.columns,
      says: said(thing.says),
      rows: thing.rows.map((row) => ({
        cells: row.cells.map((cell) => cell.kind === 'nothing' ? '' : cell.kind === 'text' ? cell.text : cell.kind === 'switch' ? `${of(cell)}: ${cell.isOn ? 'on' : 'off'}` : of(cell)),
        says: said(row.says),
      })),
      more: thing.more ? of(thing.more) : null,
    }),
    window: window && {
      heading: window.heading,
      isQuestion: window.isQuestion,
      fields: window.fields.map(({ label, text, wrong }) => ({ label, text, wrong })),
      buttons: [window.button, window.cancel].map(of),
      says: said(window.says),
    },
  }
}

export const draws: Record<string, (stage: Stage) => Promise<void>> = {
  'what is seen is what the newest screen says': async (stage) => {
    for (const screen of [bare, full, form('', null, false), form('Milk', 'This is wrong.', false), form('Milk', null, true), question, full, bare]) {
      stage.draw(screen, () => undefined)
      await settled()
      assert.deepEqual(await stage.seen(), words(screen))
    }
  },
  'it tells each thing once, with the id that stands at it': async (stage) => {
    const told: Event[] = []
    const show = (screen: Screen): Promise<void> => { stage.draw(screen, (event) => void told.push(event)); return settled() }
    await show(full)
    await stage.press('New to-do')
    await stage.press('Show more')
    await stage.press('Delete')
    await stage.press('Try again')
    await stage.turn('Done')
    assert.deepEqual(told.splice(0), [
      ...['1/0', '1/1/more', '1/1/a/2', '1/1/a/again'].map((id) => ({ kind: 'press', id })),
      { kind: 'turn', id: '1/1/a/0', isOn: false },
    ])
    await show(form('', null, false))
    await stage.type('Title', 'M')
    await stage.press('Add')
    await stage.press('Cancel')
    assert.deepEqual(told.splice(0), [{ kind: 'type', id: '1/w1/0', text: 'M' }, { kind: 'press', id: '1/w1/send' }, { kind: 'press', id: '1/w1/cancel' }])
    await stage.leave()
    assert.deepEqual(told, [{ kind: 'close', id: '1/w1' }])
  },
  'it tells with the newest way to tell': async (stage) => {
    const told: string[] = []
    stage.draw(full, () => void told.push('old'))
    await settled()
    stage.draw(full, () => void told.push('new'))
    await settled()
    await stage.press('New to-do')
    assert.deepEqual(told, ['new'])
  },
  'it tells nothing without somebody': async (stage) => {
    const told: Event[] = []
    for (const screen of [full, form('', null, false), question, full, bare]) {
      stage.draw(screen, (event) => void told.push(event))
      await settled()
    }
    assert.deepEqual(told, [])
  },
  'what is busy can’t be pressed': async (stage) => {
    const told: Event[] = []
    stage.draw(form('Milk', null, true), (event) => void told.push(event))
    await settled()
    await stage.press('Add')
    const rests = JSON.parse(JSON.stringify(full), (key, value: unknown) => key === 'isBusy' || value) as Screen
    stage.draw(rests, (event) => void told.push(event))
    await settled()
    assert.deepEqual(await stage.seen(), words(rests))
    for (const label of ['New to-do', 'Show more', 'Delete', 'Try again']) await stage.press(label)
    await stage.turn('Done')
    assert.deepEqual(told, [])
  },
}

// The back end that a tool for requests is tried on. `next` decides what comes of the next request, and `asked` holds all that arrived.
export type Wire = Readonly<{
  load: Hooks['load']
  act: Hooks['act']
  next: (what: { reply: unknown } | 'refuses' | 'breaks') => void
  asked: () => readonly (Load | Act)[]
}>

const load: Load = { domain: 'todos', procedure: 'listTodos', input: { inside: 'l1' }, after: null }
const act: Act = { domain: 'todos', procedure: 'addTodo', input: { inside: 'l1', title: 'Milk' }, number: '0b7c0000-0000-4000-8000-000000000001' }

export const sends: Record<string, (wire: Wire) => Promise<void>> = {
  'the reply is what the back end said': async (wire) => {
    for (const reply of [{ answer: 'Worked', rows: [], next: null }, { answer: 'Refused', reason: 'No.' }, { answer: 'NotFound' }]) {
      wire.next({ reply })
      assert.deepEqual(await wire.load(load), reply)
      wire.next({ reply })
      assert.deepEqual(await wire.act(act), reply)
    }
  },
  'each call asks once, with all that was handed over': async (wire) => {
    const calls = [load, load, { ...load, after: 'id-9' }, act, act]
    for (const one of calls) {
      wire.next({ reply: { answer: 'Done' } })
      await ('number' in one ? wire.act(one) : wire.load(one))
    }
    assert.deepEqual(wire.asked(), calls)
  },
  'a load without a reply throws': async (wire) => {
    for (const what of ['refuses', 'breaks'] as const) {
      wire.next(what)
      await assert.rejects(wire.load(load))
    }
  },
  'an act that nobody knows of throws, and isn’t sent again': async (wire) => {
    wire.next('breaks')
    await assert.rejects(wire.act(act))
    assert.equal(wire.asked().length, 1)
  },
  'an act that surely wasn’t stored has failed': async (wire) => {
    wire.next('refuses')
    assert.deepEqual(await wire.act(act).catch(String), { answer: 'Failed' })
  },
}

// A browser's addresses. `back` goes back as the button of the browser does.
export type Places = Readonly<{ go: Hooks['go']; back: () => void | Promise<void>; at: () => string }>

export const goes: Record<string, (places: Places) => Promise<void>> = {
  'it tells the address at once, and each time it changes': async ({ go, back, at }) => {
    const told: string[] = []
    const first = at()
    go.watch((address) => void told.push(address))
    assert.deepEqual(told, [first])
    go.open('/lists/b')
    await settled()
    assert.deepEqual([told, at()], [[first, '/lists/b'], '/lists/b'])
    await back()
    await settled()
    assert.deepEqual([told, at()], [[first, '/lists/b', first], first])
  },
  'it tells nothing once the watching has ended': async ({ go }) => {
    const told: string[] = []
    const stop = go.watch((address) => void told.push(address))
    stop()
    go.open('/lists/c')
    await settled()
    assert.equal(told.length, 1)
  },
}

// A framework may draw a moment later.
const settled = (): Promise<void> => new Promise((resolve) => void setTimeout(resolve, 20))
