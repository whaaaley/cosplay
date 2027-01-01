// The to-do app, run from its file by the engine with tools in memory, as people use it. Nothing here knows of a framework.
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { describe, it } from 'node:test'
import { setImmediate } from 'node:timers/promises'
import { start } from '../hooks/drive.ts'
import type { Hooks, Screen } from '../hooks/interface.ts'
import { backEnd, history, notebook, person } from './memory.ts'

const engine = new WebAssembly.Module(readFileSync('engine/build/engine.wasm'))
const bytes = (name: string): ArrayBuffer => new Uint8Array(readFileSync(`engine/build/${name}.program`)).buffer
const todo = bytes('todo')

const open = ({ login = 'mia' as string | null, address = '/lists/chores', titles = [] as string[], hooks = {} as Partial<Hooks>, file = todo } = {}) => {
  const [server, places, mia] = [backEnd(), history(address), person()]
  server.signIn(login)
  server.put(...titles)
  const app = start(engine, file, { draw: mia.draw, load: server.reply, act: server.reply, go: places.go, ...hooks }, login)
  return { ...mia, app, server, places, signIn: (who: string | null): void => { server.signIn(who); app.login(who) } }
}
type Here = ReturnType<typeof open>

// Until every reply has arrived that isn't held back.
const settle = async (): Promise<void> => { for (let turns = 0; turns < 20; turns++) await setImmediate() }
const opened = async (given: Parameters<typeof open>[0] = {}): Promise<Here> => {
  const here = open(given)
  await settle()
  return here
}
const startAdding = (here: Here, title: string): void => {
  here.press('New to-do')
  here.type('To-do', title)
  here.press('Add')
}
const UNKNOWN = 'We don’t know whether this worked.'
const GONE = 'This isn’t there anymore.'

describe('the list', () => {
  it('shows the to-dos of its address, under its heading and columns', async () => {
    const here = open({ titles: ['Milk', 'Bread'] })
    here.server.todos.push({ id: 'x', inside: 'other', title: 'Elsewhere', finished: false })
    await settle()
    assert.deepEqual(here.titles(), ['Milk', 'Bread'])
    assert.equal(here.screen().heading, 'To-dos')
    assert.deepEqual(here.list().columns, ['Done', 'To-do', ''])
    assert.equal(here.list().says, null)
    assert.deepEqual(here.server.asked, [{ procedure: 'listTodos', login: 'mia', input: { inside: 'chores' } }])
  })

  it('names the domain of each request', async () => {
    const domains: string[] = []
    const server = backEnd()
    const here = await opened({ hooks: { load: (one) => { domains.push(one.domain); return server.reply(one) }, act: (one) => { domains.push(one.domain); return server.reply(one) } } })
    startAdding(here, 'Milk')
    assert.deepEqual(domains, ['todos', 'todos'])
  })

  it('says that it loads, and then that nothing is there', async () => {
    const here = open()
    assert.deepEqual(here.list().says, { text: 'Loading', again: null })
    await settle()
    assert.deepEqual(here.list().says, { text: 'Nothing to do.', again: null })
    // There is no heading without anything below it.
    assert.deepEqual(here.list().columns, [])
    assert.deepEqual(here.list().rows, [])
  })

  const row = { id: 'a', title: 'Milk', finished: false, can: { edit: [], remove: false } }
  const worked = (...rows: unknown[]) => ({ answer: 'Worked', rows, next: null })
  const FAILS = 'Failed to list the to-dos.'
  for (const [what, reply, says] of [
    ['needs a sign-in', { answer: 'SignedOut' }, 'You are signed out.'],
    ['is one its contract lacks', { answer: 'NotFound' }, FAILS],
    ['is one that no contract has', { answer: 'Perhaps' }, FAILS],
    ['is nothing', undefined, FAILS],
    ['has a title that is a number', worked({ ...row, title: 7 }), FAILS],
    ['has a title that is too long', worked({ ...row, title: 'x'.repeat(201) }), FAILS],
    ['has a row without an id', worked({ ...row, id: '' }), FAILS],
    ['has the same row twice', worked(row, row), FAILS],
    ['says nothing of rights', worked({ ...row, can: undefined }), FAILS],
    ['has more rows than it may', worked(...Array.from({ length: 101 }, (_, at) => ({ ...row, id: `a${at}` }))), FAILS],
    ['says nothing of how it goes on', { answer: 'Worked', rows: [row] }, FAILS],
  ] as const) {
    it(`says so when the reply ${what}`, async () => {
      const here = open()
      here.server.trouble('listTodos', { reply })
      here.signIn('ana')
      await settle()
      assert.deepEqual(here.list().says, { text: says, again: null })
      assert.deepEqual(here.list().rows, [])
    })
  }

  it('says that it failed when there is no reply, and never offers to send it again', async () => {
    const here = await opened({ hooks: { load: () => Promise.reject(new Error('offline')) } })
    assert.deepEqual(here.list().says, { text: FAILS, again: null })
  })

  it('goes on when the tool breaks at once', async () => {
    const here = await opened({ hooks: { load: () => { throw new Error('broken') } } })
    assert.equal(here.list().says?.text, FAILS)
  })

  it('goes on below 100 to-dos, and keeps every page when it asks again', async () => {
    const here = await opened({ titles: Array.from({ length: 150 }, (_, at) => `Number ${at}`) })
    assert.equal(here.titles().length, 100)
    here.press('Show more')
    assert.equal(here.button('Show more').isBusy, true)
    here.press('Show more')
    await settle()
    assert.equal(here.titles().length, 150)
    assert.equal(here.list().more, null)
    assert.equal(here.server.asked.length, 2)
    assert.equal(here.server.asked[1].after, 'id-Number 99')
    // Somebody else changed the first page meanwhile.
    here.server.todos[3].title = 'Number 1000'
    here.turn('Number 120')
    await settle()
    assert.equal(here.server.of('listTodos').length, 4)
    assert.equal(here.switchIn('Number 120').isOn, true)
    assert.deepEqual(here.titles(), here.server.todos.map((one) => one.title))
  })
})

describe('replies that overtake each other', () => {
  const many = Array.from({ length: 150 }, (_, at) => `Number ${at}`)

  it('shows the newest of two lists, whichever comes last', async () => {
    const here = open()
    const release = here.server.hold('listTodos')
    here.signIn('ana')
    startAdding(here, 'Milk')
    await settle()
    assert.deepEqual(here.titles(), ['Milk'])
    release()
    await settle()
    assert.deepEqual(here.titles(), ['Milk'])
  })

  it('leaves out a further page when the list was asked again meanwhile', async () => {
    const here = await opened({ titles: many })
    const release = here.server.hold('listTodos')
    here.press('Show more')
    here.turn('Number 1')
    await settle()
    release()
    await settle()
    assert.equal(here.titles().length, 100)
    assert.equal(here.button('Show more').isBusy, false)
  })

  it('asks for no further page for the login before', async () => {
    const here = await opened({ titles: many })
    here.press('Show more')
    await settle()
    const release = here.server.hold('listTodos')
    here.turn('Number 1')
    await settle()
    here.signIn('ana')
    await settle()
    const asked = here.server.asked.length
    release()
    await settle()
    assert.equal(here.server.asked.length, asked)
  })
})

describe('what stands in a row', () => {
  for (const [who, kinds] of [['mia', ['switch', 'text', 'button']], ['ben', ['nothing', 'text', 'nothing']]] as const) {
    it(`goes by the rights of ${who}`, async () => {
      const here = await opened({ login: who, titles: ['Milk'] })
      assert.deepEqual(here.row('Milk').cells.map((cell) => cell.kind), kinds)
    })
  }

  it('goes by the rights on this row and this field', async () => {
    const here = open()
    const row = (title: string, edit: string[], remove: boolean) => ({ id: title, title, finished: false, can: { edit, remove } })
    here.server.trouble('listTodos', { reply: { answer: 'Worked', rows: [row('a', ['title'], false), row('b', ['finished'], false), row('c', [], true)], next: null } })
    here.signIn('ana')
    await settle()
    assert.deepEqual(here.list().rows.map((one) => one.cells.map((cell) => cell.kind)), [['nothing', 'text', 'nothing'], ['switch', 'text', 'nothing'], ['nothing', 'text', 'button']])
  })
})

describe('the switch', () => {
  it('finishes a to-do and opens it again', async () => {
    const here = await opened({ titles: ['Milk'] })
    here.turn('Milk')
    // It shows its new side while it is sent, and rests.
    assert.deepEqual([here.switchIn('Milk').isOn, here.switchIn('Milk').isBusy], [true, true])
    await settle()
    assert.deepEqual([here.switchIn('Milk').isOn, here.switchIn('Milk').isBusy], [true, false])
    assert.equal(here.server.of('listTodos').length, 2)
    here.turn('Milk')
    await settle()
    assert.equal(here.server.todos[0].finished, false)
    assert.deepEqual(here.server.of('finishTodo').map((one) => one.input), [{ id: 'id-Milk', finished: true }, { id: 'id-Milk', finished: false }])
  })

  it('sends one request however often it is turned', async () => {
    const here = await opened({ titles: ['Milk'] })
    here.turn('Milk')
    here.turn('Milk')
    await settle()
    assert.equal(here.server.of('finishTodo').length, 1)
  })

  for (const [what, trouble, says] of [
    ['was refused', { reply: { answer: 'Refused', reason: 'Somebody locked it.' } }, 'Somebody locked it.'],
    ['is for somebody who is signed out', { reply: { answer: 'SignedOut' } }, 'You are signed out.'],
    ['failed', { failed: true }, 'Failed to save the to-do.'],
  ] as const) {
    it(`goes back when it ${what}, and says so in its row alone`, async () => {
      const here = await opened({ titles: ['Milk', 'Bread'] })
      here.server.trouble('finishTodo', trouble)
      here.turn('Milk')
      await settle()
      assert.deepEqual(here.row('Milk').says, { text: says, again: null })
      assert.equal(here.row('Bread').says, null)
      assert.deepEqual([here.switchIn('Milk').isOn, here.switchIn('Milk').isBusy], [false, false])
      assert.equal(here.server.of('listTodos').length, 1)
      // The next try takes the sentence away.
      here.turn('Milk')
      assert.equal(here.row('Milk').says, null)
    })
  }

  it('says above the list that a to-do is gone, and asks for the list again', async () => {
    const here = await opened({ titles: ['Milk', 'Bread'] })
    here.server.todos.shift()
    here.turn('Milk')
    await settle()
    assert.deepEqual(here.list().says, { text: GONE, again: null })
    assert.deepEqual(here.titles(), ['Bread'])
  })

  it('can send the same request again when nobody knows whether it worked', async () => {
    const here = await opened({ titles: ['Milk'] })
    here.server.trouble('finishTodo', { lost: true })
    here.turn('Milk')
    await settle()
    assert.equal(here.row('Milk').says?.text, UNKNOWN)
    // It was stored, and the list shows it.
    assert.equal(here.switchIn('Milk').isOn, true)
    here.pressIn('Milk', 'Try again')
    await settle()
    assert.equal(here.switchIn('Milk').isOn, true)
    assert.equal(here.row('Milk').says, null)
    const [first, second] = here.server.of('finishTodo')
    assert.deepEqual(second, first)
  })
})

describe('the form', () => {
  it('adds a to-do, closes, and shows it', async () => {
    const here = await opened()
    startAdding(here, '  Milk ')
    await settle()
    assert.equal(here.screen().window, null)
    assert.deepEqual(here.titles(), ['Milk'])
    const [request] = here.server.of('addTodo')
    assert.deepEqual(request.input, { inside: 'chores', title: 'Milk' })
    assert.match(request.number ?? '', /^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$/)
  })

  it('has its heading, and starts empty each time', async () => {
    const here = await opened()
    here.press('New to-do')
    const { heading, isQuestion, fields, button, cancel } = here.window()
    assert.deepEqual([heading, isQuestion, button.label, cancel.label], ['New to-do', false, 'Add', 'Cancel'])
    assert.deepEqual(fields.map(({ label, text, wrong }) => ({ label, text, wrong })), [{ label: 'To-do', text: '', wrong: null }])
    here.type('To-do', 'Milk')
    assert.equal(here.window().fields[0].text, 'Milk')
    here.press('Cancel')
    here.press('New to-do')
    assert.equal(here.window().fields[0].text, '')
  })

  for (const [what, title, fits] of [
    ['nothing', '', false],
    ['only spaces', '   ', false],
    ['only spaces that the trim of JavaScript leaves', '\u0085', false],
    ['a mark that trim cuts off and Unicode calls no space', '\uFEFF', true],
    ['one sign too many', 'x'.repeat(201), false],
    ['as much as fits', 'x'.repeat(200), true],
    ['as many emoji as fit', '🥛'.repeat(200), true],
    ['one emoji too many', '🥛'.repeat(201), false],
    ['half a sign', 'a\uD83E', false],
    ['the sign zero', 'a\u0000', false],
  ] as const) {
    it(`measures its field as the back end does: ${what}`, async () => {
      const here = await opened()
      startAdding(here, title)
      if (fits) {
        await settle()
        assert.equal(here.screen().window, null)
        assert.equal(here.server.of('addTodo')[0].input.title, title)
        return
      }
      assert.match(here.window().fields[0].wrong ?? '', /^This (needs 1 to 200 characters|holds a sign that can’t be saved)\.$/)
      assert.equal(here.window().fields[0].text, title)
      assert.equal(here.server.of('addTodo').length, 0)
      here.type('To-do', 'Milk')
      assert.equal(here.window().fields[0].wrong, null)
    })
  }

  it('sends one request however often it is pressed', async () => {
    const here = await opened()
    startAdding(here, 'Milk')
    assert.equal(here.window().button.isBusy, true)
    here.press('Add')
    await settle()
    assert.equal(here.server.of('addTodo').length, 1)
  })

  it('stays open with the reason of a refusal and with what was typed', async () => {
    const here = await opened({ login: 'ben' })
    startAdding(here, 'Milk')
    await settle()
    assert.deepEqual(here.window().says, { text: 'You can only read this.', again: null })
    assert.deepEqual([here.window().fields[0].text, here.window().button.isBusy], ['Milk', false])
  })

  for (const [what, trouble, before] of [
    ['the reply is lost', { lost: true }, 1],
    ['the reply does not fit', { reply: { answer: 'Worked', id: 'a' } }, 0],
    ['the reply is one its contract lacks', { reply: { answer: 'NotFound' } }, 0],
    ['the reply of a second try says no rows', { reply: { answer: 'AlreadyDone' } }, 0],
    ['the reply of a second try has a row without an id', { reply: { answer: 'AlreadyDone', rows: [{ table: 'Todo' }] } }, 0],
  ] as const) {
    it(`does not know whether it worked when ${what}, and adds it once`, async () => {
      const here = await opened()
      here.server.trouble('addTodo', trouble)
      startAdding(here, 'Milk')
      await settle()
      assert.equal(here.window().says?.text, UNKNOWN)
      assert.equal(here.server.todos.length, before)
      here.press('Try again')
      await settle()
      assert.equal(here.screen().window, null)
      assert.equal(here.server.todos.length, 1)
      assert.deepEqual(here.titles(), ['Milk'])
      assert.deepEqual(here.server.of('addTodo')[1], here.server.of('addTodo')[0])
    })
  }

  it('sends again what was sent, also when something else was typed since', async () => {
    const here = await opened()
    here.server.trouble('addTodo', { lost: true })
    startAdding(here, 'Milk')
    await settle()
    here.type('To-do', 'Bread')
    here.press('Try again')
    await settle()
    assert.deepEqual(here.server.of('addTodo')[1], here.server.of('addTodo')[0])
  })

  it('draws a new number after it failed', async () => {
    const here = await opened()
    here.server.trouble('addTodo', { failed: true })
    startAdding(here, 'Milk')
    await settle()
    assert.deepEqual(here.window().says, { text: 'Failed to add the to-do.', again: null })
    here.press('Add')
    await settle()
    const [first, second] = here.server.of('addTodo')
    assert.notEqual(second.number, first.number)
  })

  it('leaves another form alone that was opened while it was sent', async () => {
    const here = await opened()
    startAdding(here, 'Milk')
    here.leave()
    here.press('New to-do')
    here.type('To-do', 'Bread')
    await settle()
    assert.equal(here.window().fields[0].text, 'Bread')
    assert.deepEqual(here.titles(), ['Milk'])
  })

  it('says at the screen what came of a form that was left', async () => {
    const here = await opened({ login: 'ben' })
    startAdding(here, 'Milk')
    here.leave()
    await settle()
    assert.deepEqual(here.screen().says, { text: 'You can only read this.', again: null })
  })
})

describe('the question', () => {
  it('asks before anything is deleted, and can be left', async () => {
    const here = await opened({ titles: ['Milk'] })
    here.pressIn('Milk', 'Delete')
    assert.deepEqual([here.window().heading, here.window().isQuestion, here.window().fields], ['Delete this to-do?', true, []])
    here.press('Cancel')
    assert.equal(here.screen().window, null)
    here.pressIn('Milk', 'Delete')
    here.leave()
    assert.equal(here.screen().window, null)
    await settle()
    assert.equal(here.server.of('deleteTodo').length, 0)
  })

  it('deletes the to-do it was opened for', async () => {
    const here = await opened({ titles: ['Milk', 'Bread'] })
    here.pressIn('Bread', 'Delete')
    here.press('Delete')
    await settle()
    assert.deepEqual(here.titles(), ['Milk'])
    assert.equal(here.screen().window, null)
    assert.deepEqual(here.server.of('deleteTodo').map((one) => one.input), [{ id: 'id-Bread' }])
  })

  it('says inside that the to-do is gone already', async () => {
    const here = await opened({ titles: ['Milk'] })
    here.pressIn('Milk', 'Delete')
    here.server.todos.pop()
    here.press('Delete')
    await settle()
    assert.equal(here.window().says?.text, GONE)
    assert.equal(here.list().says?.text, 'Nothing to do.')
  })
})

describe('another login', () => {
  it('takes away what the last one saw, at once', async () => {
    const here = await opened({ titles: ['Milk'] })
    here.pressIn('Milk', 'Delete')
    here.signIn('ben')
    assert.deepEqual([here.list().rows, here.list().says?.text, here.screen().window], [[], 'Loading', null])
    await settle()
    assert.deepEqual(here.row('Milk').cells.map((cell) => cell.kind), ['nothing', 'text', 'nothing'])
    assert.deepEqual(here.server.asked.map((one) => one.login), ['mia', 'ben'])
  })

  it('changes nothing when it is the one before', async () => {
    const here = await opened({ titles: ['Milk'] })
    here.pressIn('Milk', 'Delete')
    here.signIn('mia')
    await settle()
    assert.ok(here.window())
    assert.equal(here.server.of('listTodos').length, 1)
  })

  it('can be nobody, who is told to be signed out', async () => {
    const here = await opened({ titles: ['Milk'] })
    here.signIn(null)
    await settle()
    assert.deepEqual([here.list().rows, here.list().says?.text], [[], 'You are signed out.'])
  })

  it('never shows a reply that was asked for with the last one', async () => {
    const here = open({ titles: ['Milk'] })
    const release = here.server.hold('listTodos')
    here.signIn('ana')
    here.server.hold('listTodos')
    here.signIn('somebody')
    release()
    await settle()
    assert.ok(here.drawn.slice(1).every((one) => one.things.every((thing) => thing.kind !== 'list' || thing.rows.length === 0)))
  })

  it('has the list asked again when a write of the last one is done', async () => {
    const here = await opened()
    const release = here.server.hold('addTodo')
    startAdding(here, 'Milk')
    here.signIn('ana')
    await settle()
    release()
    await settle()
    assert.deepEqual(here.server.of('listTodos').map((one) => one.login), ['mia', 'ana', 'ana'])
    assert.deepEqual(here.titles(), ['Milk'])
  })

  it('shows nothing of a write that the last one sent', async () => {
    const here = await opened()
    const release = here.server.hold('addTodo')
    here.server.trouble('addTodo', { reply: { answer: 'Refused', reason: 'Somebody locked it.' } })
    startAdding(here, 'Milk')
    here.signIn('ana')
    release()
    await settle()
    assert.ok(!JSON.stringify(here.screen()).includes('Somebody locked it.'))
  })

  it('takes no press that was meant for the screen before', async () => {
    const here = await opened({ titles: ['Milk'] })
    const [button, turned] = [here.button('New to-do'), here.switchIn('Milk')]
    here.signIn('ana')
    await settle()
    here.say({ kind: 'press', id: button.id })
    here.say({ kind: 'turn', id: turned.id, isOn: true })
    await settle()
    assert.equal(here.screen().window, null)
    assert.equal(here.server.of('finishTodo').length, 0)
  })
})

describe('another address', () => {
  it('shows what is there, and nothing of the one before', async () => {
    const here = await opened({ titles: ['Milk'] })
    here.server.todos.push({ id: 'x', inside: 'a list/ä', title: 'Elsewhere', finished: false })
    here.press('New to-do')
    here.places.go.open('/lists/a%20list%2F%C3%A4')
    assert.deepEqual([here.list().rows, here.screen().window], [[], null])
    await settle()
    assert.deepEqual(here.titles(), ['Elsewhere'])
    here.places.back()
    await settle()
    assert.deepEqual(here.titles(), ['Milk'])
  })

  it('leaves a form alone that was opened after coming back', async () => {
    const here = await opened()
    const release = here.server.hold('addTodo')
    startAdding(here, 'Milk')
    here.places.go.open('/lists/other')
    here.places.back()
    here.press('New to-do')
    release()
    await settle()
    assert.ok(here.window())
  })

  for (const address of ['/', '/lists', '/lists/', '/lists/a/b', '/lists/%zz', '/Lists/a']) {
    it(`says that there is no page at ${address}`, async () => {
      const here = await opened({ address })
      assert.deepEqual(here.screen(), { heading: '', says: { text: 'There is no such page.', again: null }, things: [], window: null })
      assert.equal(here.server.asked.length, 0)
    })
  }

  it('may have a search and a mark behind it', async () => {
    const here = await opened({ address: '/lists/chores?from=mail#top', titles: ['Milk'] })
    assert.deepEqual(here.titles(), ['Milk'])
  })
})

describe('a button that leads somewhere', () => {
  const file = bytes('forms')

  it('opens the address of a screen with its values', async () => {
    const here = await opened({ file, titles: ['Milk'] })
    here.press('Another')
    assert.equal(here.places.visited.at(-1), '/done/chores')
    await settle()
    assert.equal(here.screen().heading, 'Done')
  })

  it('goes on once what a form sent has worked, and not before', async () => {
    const here = await opened({ file })
    here.press('New to-do')
    here.type('To-do', 'Milk')
    here.press('Add')
    assert.equal(here.places.visited.length, 1)
    await settle()
    assert.deepEqual(here.places.visited, ['/lists/chores', '/done/chores'])
  })

  it('stays where it is when the address can’t be opened', async () => {
    const places = history('/lists/chores')
    const here = await opened({ file, hooks: { go: { ...places.go, open: () => { throw new Error('no') } } } })
    here.press('Another')
    assert.deepEqual([here.screen().heading, here.screen().says?.text], ['To-dos', 'This page couldn’t be opened.'])
  })

  it('sends a request by itself, and says at the screen what came of it', async () => {
    const here = await opened({ file, login: 'ben' })
    here.press('Add milk')
    assert.equal(here.button('Add milk').isBusy, true)
    await settle()
    assert.equal(here.screen().says?.text, 'You can only read this.')
  })
})

describe('two lists on one screen', () => {
  const file = bytes('forms')
  const filled = (): Here => {
    const here = open({ file, titles: ['Milk', 'Bread'] })
    here.server.todos[1].finished = true
    here.signIn('ana')
    return here
  }

  it('shows each with its own rows', async () => {
    const here = filled()
    await settle()
    assert.deepEqual([here.titles(0), here.titles(1)], [['Milk', 'Bread'], ['Bread']])
    assert.deepEqual([here.list(0).columns, here.list(1).columns], [['To-do', 'Note'], ['Finished']])
  })

  it('shows one while the other still loads', async () => {
    const here = open({ file, titles: ['Milk'] })
    here.server.hold('listTodos')
    here.signIn('ana')
    await settle()
    assert.deepEqual([here.list(0).says?.text, here.list(1).says?.text], ['Loading', 'Nothing is finished.'])
  })

  it('says at one alone that it failed', async () => {
    const here = filled()
    here.server.trouble('listFinished', { failed: true })
    here.signIn('mia')
    await settle()
    assert.deepEqual([here.titles(0), here.list(0).says], [['Milk', 'Bread'], null])
    assert.deepEqual(here.list(1).says, { text: 'Failed to list what is finished.', again: null })
  })

  it('asks for both again after a write', async () => {
    const here = await opened({ file })
    here.press('Add milk')
    await settle()
    assert.deepEqual([here.server.of('listTodos').length, here.server.of('listFinished').length], [2, 2])
    assert.deepEqual(here.titles(), ['Milk'])
  })

  it('goes on below one alone', async () => {
    const here = await opened({ file, titles: Array.from({ length: 101 }, (_, at) => `Number ${at}`) })
    here.press('Show more')
    await settle()
    assert.deepEqual([here.titles(0).length, here.titles(1).length, here.server.of('listFinished').length], [101, 0, 1])
  })

  it('says the sentence the program has for an answer', async () => {
    const here = await opened({ file })
    here.signIn(null)
    await settle()
    assert.deepEqual([here.list(0).says?.text, here.list(1).says?.text], ['Sign in to see your to-dos.', 'Sign in to see your to-dos.'])
  })
})

describe('a value that can be missing', () => {
  const file = bytes('forms')
  for (const [what, typed, sent, shown] of [['nothing', ' ', null, ''], ['something', ' Two bottles ', 'Two bottles', 'Two bottles']] as const) {
    it(`is sent and shown as ${what}`, async () => {
      const here = await opened({ file })
      here.press('New to-do')
      here.type('To-do', 'Milk')
      here.type('Note', typed)
      here.press('Add')
      await settle()
      assert.deepEqual(here.server.of('addTodo')[0].input, { inside: 'chores', title: 'Milk', note: sent })
      here.places.back()
      await settle()
      assert.deepEqual(here.row('Milk').cells.map((cell) => cell.kind === 'text' && cell.text), ['Milk', shown])
    })
  }
})

describe('one thing that is loaded', () => {
  const file = bytes('note')
  const begin = ({ login = 'mia' as string | null, address = '/notes/id-Plans', hooks = {} as Partial<Hooks> } = {}) => {
    const [server, places, mia] = [notebook(), history(address), person()]
    server.signIn(login)
    server.put('Plans', 'Songs')
    const app = start(engine, file, { draw: mia.draw, load: server.reply, act: server.reply, go: places.go, ...hooks }, login)
    return { ...mia, app, server, places, signIn: (who: string | null): void => { server.signIn(who); app.login(who) } }
  }
  const begun = async (given: Parameters<typeof begin>[0] = {}) => {
    const here = begin(given)
    await settle()
    return here
  }
  const rename = (here: ReturnType<typeof begin>, title: string): void => {
    here.press('Edit')
    here.type('Title', title)
    here.press('Save')
  }
  const reads = (title: string): string[] => ['Only you can read it.', title, '[Edit]', '[Hide]', '[Back]', 'Mia']

  it('stands where the program says, beside what needs nothing of it', async () => {
    const here = begin()
    assert.deepEqual(here.reads(), ['Only you can read it.', '(Loading)', '[Back]', '(Loading)'])
    await settle()
    assert.deepEqual(here.reads(), reads('Plans'))
    assert.deepEqual(here.server.of('getNote'), [{ procedure: 'getNote', login: 'mia', input: { id: 'id-Plans' } }])
  })

  it('needs nothing of what else is loaded', async () => {
    const here = begin()
    const release = here.server.hold('getNote')
    here.signIn('ana')
    here.signIn('mia')
    await settle()
    release()
    await settle()
    assert.deepEqual(here.reads(), reads('Plans'))
    const other = here.server.hold('getNote')
    here.places.go.open('/notes/id-Songs')
    await settle()
    assert.deepEqual(here.reads(), ['Only you can read it.', '(Loading)', '[Back]', 'Mia'])
    other()
    await settle()
    assert.deepEqual(here.reads(), reads('Songs'))
  })

  const FAILS = 'Failed to get the note.'
  const note = { id: 'a', title: 'Plans', remark: null }
  for (const [what, trouble, says] of [
    ['finds nothing', { reply: { answer: 'NotFound' } }, 'There is no such note.'],
    ['needs a sign-in', { reply: { answer: 'SignedOut' } }, 'You are signed out.'],
    ['failed', { failed: true }, FAILS],
    ['never came', { lost: true }, FAILS],
    ['has a title that is a number', { reply: { ...note, answer: 'Worked', title: 7 } }, FAILS],
    ['lacks a field', { reply: { answer: 'Worked', id: 'a', title: 'Plans' } }, FAILS],
    ['gives nothing', { reply: { answer: 'Done' } }, FAILS],
  ] as const) {
    it(`says so in its place when the reply ${what}`, async () => {
      const here = begin()
      here.server.trouble('getNote', trouble)
      here.signIn('ana')
      here.server.trouble('getNote', trouble)
      here.signIn('mia')
      await settle()
      assert.deepEqual(here.reads(), ['Only you can read it.', `(${says})`, '[Back]', 'Mia'])
    })
  }

  it('says how each of two stands that one button needs', async () => {
    const here = await begun()
    const [note, author] = [here.server.hold('getNote'), here.server.hold('getAuthor')]
    here.server.trouble('getNote', { lost: true })
    here.server.trouble('getAuthor', { lost: true })
    here.places.go.open('/signing/id-Plans')
    assert.deepEqual(here.reads(), ['(Loading)'])
    author()
    await settle()
    assert.deepEqual(here.reads(), ['(Loading)', '(Failed to get the author.)'])
    note()
    await settle()
    assert.deepEqual(here.reads(), [`(${FAILS})`, '(Failed to get the author.)'])
    here.places.back()
    here.places.go.open('/signing/id-Plans')
    await settle()
    here.press('Sign')
    assert.deepEqual(here.server.of('signNote')[0].input, { id: 'id-Plans', name: 'Mia' })
  })

  it('is there for nobody who may not read it', async () => {
    const here = await begun({ login: 'dan' })
    assert.deepEqual(here.reads(), ['Only you can read it.', '(There is no such note.)', '[Back]', '(There is no such note.)'])
  })

  it('begins a form, and a value that is missing begins it empty', async () => {
    const here = await begun()
    here.press('Edit')
    assert.deepEqual(here.window().fields.map(({ label, text, wrong }) => [label, text, wrong]), [['Title', 'Plans', null], ['Remark', '', null]])
    here.type('Title', 'Plans for May')
    here.type('Remark', 'Soon')
    here.press('Save')
    await settle()
    assert.deepEqual(here.server.of('updateNote')[0].input, { id: 'id-Plans', newTitle: 'Plans for May', newRemark: 'Soon' })
    assert.equal(here.screen().window, null)
    assert.deepEqual(here.reads(), reads('Plans for May'))
    here.press('Edit')
    assert.deepEqual(here.window().fields.map(({ text }) => text), ['Plans for May', 'Soon'])
  })

  it('sends what a form began with when nothing was typed', async () => {
    const here = await begun()
    here.press('Edit')
    here.press('Save')
    await settle()
    assert.deepEqual(here.server.of('updateNote')[0].input, { id: 'id-Plans', newTitle: 'Plans', newRemark: null })
  })

  it('leaves an open form as it was when it changes', async () => {
    const here = await begun()
    here.server.trouble('updateNote', { lost: true })
    rename(here, 'May')
    here.server.notes[0].remark = 'From somebody else'
    here.type('Title', 'June')
    await settle()
    assert.equal(here.reads()[1], 'May')
    assert.deepEqual(here.window().fields.map(({ text }) => text), ['June', ''])
  })

  it('goes along to a procedure and into an address', async () => {
    const here = await begun()
    here.press('Hide')
    await settle()
    assert.deepEqual(here.server.of('hideNote')[0].input, { id: 'id-Plans' })
    assert.equal(here.places.visited.at(-1), '/hidden/id-Plans')
  })

  // Whoever saves an old value would undo what was just stored.
  const rests = (here: ReturnType<typeof begin>): boolean[] => [here.button('Edit'), here.buttonIn('Songs', 'Rename'), here.button('Hide'), here.button('Back'), here.buttonIn('Songs', 'Drop')].map((one) => one.isBusy)

  it('begins no form while something is sent, and none before the new values came', async () => {
    const here = await begun()
    assert.deepEqual(rests(here), [false, false, false, false, false])
    const [sent, note, notes] = [here.server.hold('updateNote'), here.server.hold('getNote'), here.server.hold('listNotes')]
    rename(here, 'May')
    here.press('Cancel')
    assert.deepEqual(rests(here), [true, true, false, false, false])
    here.press('Edit')
    assert.equal(here.screen().window, null)
    sent()
    await settle()
    assert.deepEqual([here.reads(), rests(here)], [reads('Plans'), [true, true, false, false, false]])
    here.press('Edit')
    assert.equal(here.screen().window, null)
    note()
    await settle()
    assert.deepEqual([here.reads(), rests(here)], [reads('May'), [false, true, false, false, false]])
    notes()
    await settle()
    assert.deepEqual(rests(here), [false, false, false, false, false])
    here.press('Edit')
    assert.equal(here.window().fields[0].text, 'May')
  })

  it('begins no form while a write of the visit before is under way', async () => {
    const here = await begun()
    const sent = here.server.hold('updateNote')
    rename(here, 'May')
    here.places.go.open('/hidden/id-Plans')
    here.places.back()
    await settle()
    assert.deepEqual(rests(here), [true, true, false, false, false])
    sent()
    await settle()
    assert.deepEqual([here.reads(), rests(here)], [reads('May'), [false, false, false, false, false]])
    assert.deepEqual(['getNote', 'listNotes'].map((one) => here.server.of(one).length), [3, 3])
  })

  it('shows what is stored when nobody knows whether a write was', async () => {
    const here = await begun()
    here.server.trouble('updateNote', { lost: true })
    rename(here, 'May')
    await settle()
    assert.equal(here.window().says?.text, UNKNOWN)
    assert.equal(here.button('Try again').isBusy, false)
    assert.deepEqual([here.reads(), here.titles()], [reads('May'), ['May', 'Songs']])
    here.press('Cancel')
    here.press('Edit')
    assert.equal(here.window().fields[0].text, 'May')
  })

  it('begins no form before it is seen what is stored', async () => {
    const here = await begun()
    const [note, notes] = [here.server.hold('getNote'), here.server.hold('listNotes')]
    here.server.trouble('updateNote', { lost: true })
    rename(here, 'May')
    await settle()
    here.press('Cancel')
    assert.deepEqual(rests(here), [true, true, false, false, false])
    note()
    await settle()
    assert.deepEqual(rests(here), [false, true, false, false, false])
    notes()
    await settle()
    assert.deepEqual([here.titles(), rests(here)], [['May', 'Songs'], [false, false, false, false, false]])
  })

  it('is gone, with all that needs it, when it can’t be had again', async () => {
    const here = await begun()
    const release = here.server.hold('updateNote')
    rename(here, 'May')
    here.server.trouble('getNote', { failed: true })
    release()
    await settle()
    assert.deepEqual(here.reads(), ['Only you can read it.', `(${FAILS})`, '[Back]', 'Mia'])
  })

  it('says inside of the form that it is gone, and in its own place too', async () => {
    const here = await begun()
    here.press('Edit')
    here.server.notes.shift()
    here.press('Save')
    await settle()
    assert.deepEqual(here.window().says, { text: GONE, again: null })
    assert.equal(here.reads()[1], '(There is no such note.)')
  })
})

describe('starting and stopping', () => {
  it('refuses a file that is none', () => {
    const go = history('/').go
    const hooks = { draw: () => undefined, load: async () => null, act: async () => null, go }
    const mark = 0x736f6389
    const empty = [mark, 2, 0, 0, 0]
    start(engine, new Uint32Array(empty).buffer, hooks, null)
    for (const numbers of [[], [1, 2, 0, 0, 0], [mark, 1, 0, 0, 0], [mark, 2, 5], [...empty, 0]]) assert.throws(() => start(engine, new Uint32Array(numbers).buffer, hooks, null), RangeError)
    assert.throws(() => start(engine, todo.slice(0, -4), hooks, null), RangeError)
    assert.throws(() => start(engine, new ArrayBuffer(3), hooks, null), RangeError)
  })

  it('draws nothing, asks nothing and watches no address once it is stopped', async () => {
    const here = await opened({ titles: Array.from({ length: 101 }, (_, at) => `Number ${at}`) })
    startAdding(here, 'Milk')
    here.app.stop()
    const [drawn, asked] = [here.drawn.length, here.server.asked.length]
    assert.equal(here.places.watching.size, 0)
    here.places.go.open('/lists/other')
    here.signIn('ana')
    here.say({ kind: 'press', id: here.button('New to-do').id })
    here.say({ kind: 'press', id: here.button('Show more').id })
    await settle()
    assert.deepEqual([here.drawn.length, here.server.asked.length], [drawn, asked])
  })

  it('asks for no further page when it is stopped between two', async () => {
    const here = await opened({ titles: Array.from({ length: 101 }, (_, at) => `Number ${at}`) })
    here.press('Show more')
    await settle()
    const release = here.server.hold('listTodos')
    here.turn('Number 1')
    await settle()
    const asked = here.server.asked.length
    here.app.stop()
    release()
    await settle()
    assert.equal(here.server.asked.length, asked)
  })

  it('goes on after a drawing that broke, and lets the page know of it', async () => {
    const [server, places, mia] = [backEnd(), history('/lists/chores'), person()]
    const errors: unknown[] = []
    // A browser tells its page of an uncaught error and of one given to reportError in the same event, and either will do.
    const scope = globalThis as { reportError?: (error: unknown) => void }
    const { reportError } = scope
    scope.reportError = (error) => { errors.push(error) }
    const caught = (error: unknown): void => { errors.push(error) }
    process.setUncaughtExceptionCaptureCallback(caught)
    try {
      let isBroken = true
      const draw: Hooks['draw'] = (screen: Screen, tell) => {
        if (isBroken) { isBroken = false; throw new Error('no such component') }
        mia.draw(screen, tell)
      }
      start(engine, todo, { draw, load: server.reply, act: server.reply, go: places.go }, 'mia')
      await settle()
    } finally {
      process.setUncaughtExceptionCaptureCallback(null)
      scope.reportError = reportError
    }
    assert.equal(mia.screen().heading, 'To-dos')
    assert.deepEqual(errors.map(String), ['Error: no such component'])
  })
})
