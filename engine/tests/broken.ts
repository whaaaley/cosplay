// The tools in memory keep every promise, and each of them with one fault breaks the promise it is about.
import assert from 'node:assert/strict'
import { describe, it } from 'node:test'
import type { Act, Event, Hooks, Load, Screen } from '../hooks/interface.ts'
import { history } from './memory.ts'
import { draws, goes, type Places, sends, type Stage, type Wire, words } from './promises.ts'

type Draw = Hooks['draw']
// A stage that keeps the screen as it is. What is drawn goes through `change` first.
const stage = (change: (draw: Draw) => Draw = (draw) => draw, press: (tell: (event: Event) => void, event: Event) => void = (tell, event) => tell(event)): Stage => {
  let shown: Screen
  let say: (event: Event) => void
  const buttons = (): { id: string; label: string; isBusy: boolean }[] => {
    const found: { id: string; label: string; isBusy: boolean }[] = []
    const walk = (value: unknown): void => {
      if (typeof value !== 'object' || value === null) return
      if ('label' in value && 'isBusy' in value) found.push(value as never)
      Object.values(value).forEach(walk)
    }
    walk(shown.window ?? shown)
    return found
  }
  const find = (label: string) => buttons().find((one) => one.label === label)!
  return {
    draw: change((screen, tell) => { shown = screen; say = tell }),
    seen: () => words(shown),
    press: (label) => { if (!find(label).isBusy) press(say, { kind: 'press', id: find(label).id }) },
    turn: (label) => { if (!find(label).isBusy) press(say, { kind: 'turn', id: find(label).id, isOn: false }) },
    type: (label, text) => press(say, { kind: 'type', id: shown.window!.fields.find((one) => one.label === label)!.id, text }),
    leave: () => press(say, { kind: 'close', id: shown.window!.id }),
  }
}

const wire = (change: (send: (one: Load | Act) => Promise<unknown>) => (one: Load | Act) => Promise<unknown> = (send) => send): Wire => {
  const asked: (Load | Act)[] = []
  let next: Parameters<Wire['next']>[0] = 'breaks'
  const send = change(async (one) => {
    asked.push(one)
    if (next === 'breaks') throw new Error('the connection broke')
    if (next !== 'refuses') return next.reply
    if ('number' in one) return { answer: 'Failed' }
    throw new Error('the server broke')
  })
  return { load: send, act: send, next: (what) => { next = what }, asked: () => asked }
}

const places = (change: (go: Hooks['go']) => Hooks['go'] = (go) => go): Places => {
  const made = history('/lists/a')
  return { go: change(made.go), back: made.back, at: () => made.visited.at(-1)! }
}

const faults = {
  draws: {
    'shows the screen before': [() => { let last: Screen | undefined; return stage((draw) => (screen, tell) => { draw(last ?? screen, tell); last = screen }) }, 'what is seen is what the newest screen says'],
    'leaves out what is wrong with a field': [() => stage((draw) => (screen, tell) => draw({ ...screen, window: screen.window && { ...screen.window, fields: screen.window.fields.map((one) => ({ ...one, wrong: null })) } }, tell)), 'what is seen is what the newest screen says'],
    'shows a sentence as if it were a text': [() => stage((draw) => (screen, tell) => draw({ ...screen, things: screen.things.map((one) => one.kind === 'says' ? { kind: 'text', text: one.text } : one) }, tell)), 'what is seen is what the newest screen says'],
    'tells twice': [() => stage(undefined, (tell, event) => { tell(event); tell(event) }), 'it tells each thing once, with the id that stands at it'],
    'keeps the first way to tell': [() => { let first: ((event: Event) => void) | undefined; return stage((draw) => (screen, tell) => draw(screen, first ??= tell)) }, 'it tells with the newest way to tell'],
    'tells by itself': [() => stage((draw) => (screen, tell) => { draw(screen, tell); tell({ kind: 'press', id: '1/0' }) }), 'it tells nothing without somebody'],
    'lets a busy switch be turned': [() => { const made = stage(); let say: (event: Event) => void; return { ...made, draw: (screen: Screen, tell: (event: Event) => void) => { say = tell; made.draw(screen, tell) }, turn: () => { say({ kind: 'turn', id: '1/1/a/0', isOn: false }) } } }, 'what is busy can’t be pressed'],
    'lets a busy button be pressed': [() => { const made = stage(); return { ...made, draw: (screen: Screen, tell: (event: Event) => void) => made.draw({ ...screen, window: screen.window && { ...screen.window, button: { ...screen.window.button, isBusy: false } } }, tell) } }, 'what is busy can’t be pressed'],
  },
  sends: {
    'makes up a reply': [() => wire((send) => async (one) => { await send(one); return { answer: 'Done' } }), 'the reply is what the back end said'],
    'keeps a reply for later': [() => { const kept = new Map<string, Promise<unknown>>(); return wire((send) => (one) => { const key = JSON.stringify(one); if (!kept.has(key)) kept.set(key, send(one)); return kept.get(key)! }) }, 'each call asks once, with all that was handed over'],
    'loses where a list goes on': [() => wire((send) => (one) => send('number' in one ? one : { ...one, after: null })), 'each call asks once, with all that was handed over'],
    'calls a load empty that broke': [() => wire((send) => (one) => send(one).catch(() => ({ answer: 'Worked', rows: [], next: null }))), 'a load without a reply throws'],
    'sends an act again by itself': [() => wire((send) => (one) => send(one).catch(() => send(one))), 'an act that nobody knows of throws, and isn’t sent again'],
    'calls an act failed that nobody knows of': [() => wire((send) => (one) => send(one).catch(() => ({ answer: 'Failed' }))), 'an act that nobody knows of throws, and isn’t sent again'],
    'throws when surely nothing was stored': [() => wire((send) => async (one) => { const reply = await send(one); if ((reply as { answer: string }).answer === 'Failed') throw new Error('failed'); return reply }), 'an act that surely wasn’t stored has failed'],
  },
  goes: {
    'says nothing at first': [() => places((go) => ({ ...go, watch: (tell) => { let isFirst = true; return go.watch((address) => { if (!isFirst) tell(address); isFirst = false }) } })), 'it tells the address at once, and each time it changes'],
    'doesn’t hear of going back': [() => places((go) => ({ open: go.open, watch: (tell) => { let told = 0; return go.watch((address) => { if (told++ < 2) tell(address) }) } })), 'it tells the address at once, and each time it changes'],
    'never stops': [() => places((go) => ({ ...go, watch: (tell) => { go.watch(tell); return () => undefined } })), 'it tells nothing once the watching has ended'],
  },
}

const hold = <T>(name: string, promises: Record<string, (tool: T) => Promise<void>>, sound: () => T, broken: Record<string, readonly (string | (() => T))[]>): void => {
  describe(name, () => {
    for (const [promise, holds] of Object.entries(promises)) it(promise, () => holds(sound()))
    for (const [fault, [make, promise]] of Object.entries(broken)) {
      it(`notices a tool that ${fault}`, () => assert.rejects(promises[promise as string]((make as () => T)()), assert.AssertionError))
    }
  })
}
hold('draw', draws, () => stage(), faults.draws)
hold('load and act', sends, () => wire(), faults.sends)
hold('go', goes, () => places(), faults.goes)
