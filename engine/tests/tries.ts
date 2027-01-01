// Breaks the engine, the driver and the packer on purpose, one change at a time in a copy, and looks whether a test notices.
// scripts/tries runs it. It names what each change was noticed by, and ends with 1 when one of them was not.
import { spawn } from 'node:child_process'
import { cpSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { availableParallelism, tmpdir } from 'node:os'
import { join } from 'node:path'

const [drive, values, file, wat, packed, presses, procedures, screens] = ['engine/hooks/drive.ts', 'engine/hooks/values.ts', 'engine/hooks/file.ts', 'engine/engine.wat', 'src/packed/packed.go', 'src/packed/presses.go', 'src/packed/procedures.go', 'src/packed/screens.go']

// What is wrong then, where, what stands there, and what takes its place.
const tries: readonly (readonly [string, string, string, string])[] = [
  // the list
  ['a list never says that it loads', drive, "const LOADING = 'Loading'", "const LOADING = ''"],
  ['only the first load of a screen is asked', drive, 'here?.listings.forEach((_, at) => void load(at))', 'void (here && load(0))'],
  ['a program’s own sentence is not said', drive, 'if (own !== undefined) return own', ''],
  ['a longer list falls back to its first page', drive, 'Math.max(1, listing.pages.length)', '1'],
  ['the next page is asked for twice', drive, 'Number(listing.isMore), 1) === 0', '0, 1) === 0'],
  ['the second page is the first again', drive, 'listing.pages.at(-1)!.next)', 'null)'],
  ['more stays at the end of a list', drive, 'pages.at(-1)!.next !== null ?', 'true ?'],
  ['a list keeps its old rows when it fails', drive, 'says: got.says, pages: [], isMore: false', 'says: null, isMore: false'],
  ['a failed list says what is for a write', drive, 'return said === FAILED ? fails : UNSURE', 'return UNSURE'],
  ['a load that failed can be sent again', drive, 'says: said(note ?? [LOADING, why, empty, null][what], id, null)', "says: said(note ?? [LOADING, why, empty, null][what], id, why as never)"],
  ['a reply that came too late is shown', drive, '=> hasStopped || here?.listings !== listings || listing.turn !== turn', '=> hasStopped'],
  ['a further page that came too late is shown', drive, 'if (hasStopped || listing.turn !== turn) return', 'if (hasStopped) return'],
  ['the visit before asks for its next page', drive, 'hasStopped || here?.listings !== listings || listing.turn', 'hasStopped || listing.turn'],
  ['an empty list has headings', drive, 'rows.length === 0 ? [] : cells.map', 'cells.map'],
  ['columns have no heading', drive, "one.of === 'button' ? '' : one.label", "''"],
  // the switch
  ['a switch shows its new side only after the reply', drive, '{ isBusy: true, turned: message.turned }', '{ isBusy: true }'],
  ['a switch stays where it was turned to after a refusal', drive, 'if (said !== 0) slot.turned = null', ''],
  ['a switch sends its old side', drive, 'turned: event.isOn', 'turned: !event.isOn'],
  ['a row’s sentence stays when it is tried again', drive, 'quiet(slot.owner)', ''],
  ['a row’s sentence stands in every row', drive, 'slots.values().find((slot) => slot.owner === owner &&', 'slots.values().find((slot) => owner !== \'\' &&'],
  ['a gone row is not said above the list', drive, "source.of === 'row' && text === GONE", 'false'],
  // the form
  ['trying again sends what is typed now', drive, "'Try again', false, () => void send(retry))", "'Try again', false, () => void send({ ...retry, input: { ...retry.input, ...(window && window.typed.length > 0 ? { title: window.typed[0] } : {}) } }))"],
  ['trying again draws a new number', drive, "'Try again', false, () => void send(retry))", "'Try again', false, () => void send({ ...retry, number: crypto.randomUUID() }))"],
  ['the number stays the same after a failure', drive, 'number: crypto.randomUUID()', "number: '00000000-0000-4000-8000-000000000000'"],
  ['a form stays open after it worked', drive, "if ((follows & 1) !== 0 && source.of === 'window' && window === source.window) window = null", ''],
  ['a reply closes whatever form is open', drive, "source.of === 'window' && window === source.window) window = null", "source.of === 'window') window = null"],
  ['what came of a form that was left is lost', drive, "if (source.of === 'window' && window !== source.window) says = text\n    else if", "if (source.of === 'window' && window !== source.window) return\n    if"],
  ['a form opens with what was typed last', drive, "start === null ? ''", "start === null ? window?.typed[0] ?? slots.values().next().value?.says ?? 'x'"],
  ['what is typed is not kept', drive, 'typed[at] = event.text', ''],
  ['a wrong field stays wrong when one types', drive, 'wrong[at] = null', ''],
  ['what is wrong is not said', drive, 'source.window.wrong = wrong', ''],
  ['cancel does nothing', drive, "'Cancel', false, close)", "'Cancel', false, () => undefined)"],
  ['leaving a form does nothing', drive, "if (event.kind === 'close') close()", ''],
  ['a button never rests', drive, 'slots.get(sends)?.isBusy ?? false', 'false'],
  ['a question is taken for a form', drive, 'isQuestion: form.isQuestion', 'isQuestion: false'],
  // one thing that is loaded
  ['what needs the thing stands there before it came', drive, 'whys[load] !== null)', 'false && load)'],
  ['the sentence stands at all that needs the thing', drive, 'for (const load of untold) told.add(load)', ''],
  ['a second thing that is missing isn’t said', drive, 'untold.map((load) =>', 'untold.slice(0, 1).map((load) =>'],
  ['two that load say it twice', drive, '[...new Set(untold.map((load) => whys[load]!))]', 'untold.map((load) => whys[load]!)'],
  ['two things wait for each other', drive, 'needsOf(thing).filter((load) => whys[load] !== null)', 'needsOf(thing).length === 0 ? [] : [...whys.keys()].filter((load) => whys[load] !== null)'],
  ['the sentence is taken for a text', drive, "({ kind: 'says', text })", "({ kind: 'text', text })"],
  ['a text of the program is lost', drive, "thing.of === 'text' ? thing.text :", "thing.of === 'text' ? '' :"],
  ['a value is shown as it was typed into the program', drive, 'String(valueOf(thing.value, scope) ?? \'\')', "'note.title'"],
  ['a form with stored values begins empty', drive, "valueOf(start, { ...nothing, params }) ?? ''", "''"],
  ['a missing value begins a form as a word', drive, "valueOf(start, { ...nothing, params }) ?? ''", 'valueOf(start, { ...nothing, params })'],
  ['a form begins while something is sent', drive, 'sending > 0 || ', ''],
  ['a form begins before the new values came', drive, 'sending > 0 || from.some((at) => here!.listings[at].isAsking)', 'sending > 0'],
  ['the screen hears only later that it asks again', drive, 'for (const listing of here?.listings ?? []) listing.isAsking = true\n    render()', 'render()'],
  ['a form in a row minds nothing', drive, "source.of === 'row' ? [source.load] : loadsIn(args)", 'loadsIn(args)'],
  ['each button that opens a form rests', drive, 'forms[to].fields.every(({ start }) => start === null)', 'false'],
  ['a write of the visit before is forgotten', drive, 'visit++\n', 'visit++\n    sending = 0\n'],
  ['only single things are asked again after a write of the visit before', drive, 'if ((follows & 2) !== 0) renew()', 'if (!isHere) here?.listings.forEach((one, at) => { if (procedures[here!.screen.loads[at].to].gives.of === \'fields\') void load(at) })\n    else if ((follows & 2) !== 0) renew()'],
  ['a form begins with old values when nobody knows', drive, 'if ((follows & 2) !== 0) renew()', 'if (follows === 6) { render(); again() }\n    else if ((follows & 2) !== 0) renew()'],
  ['a button forgets what it takes along then', drive, '...thing.does.args, ...(thing.does.next?.args ?? [])', '...[]'],
  ['one thing is taken whatever it holds', values, 'return fitsAll(gives.fields, reply) ? { came: 0', 'return true ? { came: 0'],
  ['nothing is asked again when nobody knows', wat, '(select (i32.const 6)', '(select (i32.const 4)'],
  // another login, another address
  ['another login keeps what stands there', drive, 'who = next\n      begin()', 'who = next'],
  ['the same login begins anew', drive, 'hasStopped || next === who', 'hasStopped'],
  ['ids are the same for the next login', drive, 'visit++', 'visit = 1'],
  ['a form stays open at another address', drive, 'window = null\n    here = null', 'here = null'],
  ['a write of the visit before is said to this one', drive, 'const isHere = visit === sentIn', 'const isHere = true'],
  ['the list isn’t asked again after a write of the visit before', drive, 'if ((follows & 2) !== 0) renew()', 'if (isHere && (follows & 2) !== 0) renew()'],
  ['what stands behind an address counts', drive, "address.replace(/[?#].*$/s, '')", 'address'],
  ['an address is not decoded', drive, 'safe(() => decodeURIComponent(part)).data', 'part'],
  ['an address may go on behind its end', drive, '`^${pattern}$`', '`^${pattern}`'],
  ['the address is written as it is', drive, 'encodeURIComponent(String(valueOf(args[part.param], scope)))', "''"],
  // what the tools do wrong
  ['a tool that throws stops the screen', drive, 'return error ? nobodyKnows : replyOf(procedure, data)', 'if (error) throw error\n    return replyOf(procedure, data)'],
  ['an address that can’t be opened is not said', drive, 'says = NOT_OPENED', ''],
  ['a drawing that broke is kept quiet', drive, 'if (error) queueMicrotask(() => { throw error })', ''],
  ['one goes on before the reply', drive, 'void send({ slot: id', 'if (next !== null) open(next)\n      void send({ slot: id'],
  ['nobody goes on after the reply', drive, 'if ((follows & 1) !== 0 && next !== null) open(next)', ''],
  ['a domain is not named', drive, 'hooks.load({ domain: procedure.domain', "hooks.load({ domain: ''"],
  // stopping
  ['stop only stops the drawing', drive, 'hasStopped || here?.listings !== listings || listing.turn !== turn\n', 'here?.listings !== listings || listing.turn !== turn\n'],
  ['stop keeps watching the address', drive, 'unwatch()', ''],
  ['stop keeps taking presses', drive, 'hasStopped = true\n      actions = new Map()', 'hasStopped = true'],
  ['a reply after the stop is shown', drive, 'if (hasStopped) return\n    const isHere', 'const isHere'],
  // values
  ['a text may be too long', values, 'size >= least && size <= most', 'size >= least'],
  ['a text may be too short', values, 'size >= least && size <= most', 'size <= most'],
  ['a text is measured in halves of signs', values, '[...value].length', 'value.length'],
  ['the spaces of JavaScript count', values, "text.replace(around, '')", 'text.trim()'],
  ['half a sign is sent', values, 'value.isWellFormed() && ', ''],
  ['the sign zero is sent', values, " && !value.includes('\\0')", ''],
  ['an empty value that can be missing is sent as a text', values, 'return { value: null, wrong: null }', "return { value: '', wrong: null }"],
  ['any reply is taken', values, '!fitsAll(gives.fields, row) || ', ''],
  ['a page may hold more rows than it may', values, 'rows.length > gives.limit', 'false'],
  ['a page need not say how it goes on', values, '!(next === null || isText(next))', 'false'],
  ['the same row can come twice', values, 'new Set(made.map(({ id }) => id)).size === made.length', 'made.length >= 0'],
  ['rights may be missing', values, ' || !isObject(row.can)) return null', ') return null\n    row.can ??= { edit: [], remove: false }'],
  ['each field is open', values, 'edit.includes(name) ? bits | 1 << at : bits', 'bits | 1 << at'],
  ['the rows name the fields by the wrong bit', values, '1 << at', '1 << at + 1'],
  ['a row can always be removed', values, 'remove: Number(remove)', 'remove: 1'],
  ['a second try need not say its rows', values, "if (answer === 'AlreadyDone' && !areRows(reply.rows)) return nobodyKnows", ''],
  // the engine
  ['every button is there for everyone', wat, '(i32.eqz (i32.and (i32.load (local.get $at)) (i32.xor (local.get $edit) (i32.const -1))))', '(i32.const 1)'],
  ['whoever can edit can remove', wat, '(i32.le_u (i32.load (i32.add (local.get $at) (i32.const 4))) (local.get $remove))', '(i32.const 1)'],
  ['what is being sent can be sent again', wat, '(if (local.get $is_busy) (then (return (i32.const 0))))', ''],
  ['what doesn’t fit is sent', wat, '(if (i32.eqz (local.get $fits)) (then (return (i32.const 1))))', ''],
  ['no list is ever empty', wat, '(select (i32.const 3) (i32.const 2) (local.get $rows))', '(i32.const 3)'],
  ['an answer the contract lacks is taken', wat, '(then (local.set $came (i32.const 32)))', '(then (nop))'],
  ['what was done by an earlier try is an error', wat, '(i32.and (local.get $came) (i32.const 55))', '(local.get $came)'],
  ['nobody can try again', wat, '(select (i32.const 6) (i32.const 0) (i32.eq (local.get $came) (i32.const 32)))', '(i32.const 0)'],
  ['what surely failed is offered again', wat, '(select (i32.const 6) (i32.const 0) (i32.eq (local.get $came) (i32.const 32)))', '(i32.const 4)'],
  ['a gone row leaves the list as it is', wat, '(then (return (i32.const 1) (i32.const 2)))', '(then (return (i32.const 1) (i32.const 0)))'],
  // the file
  ['a file of another tool is read', file, 'if (next() !== MARK)', 'if (next() === -1)'],
  ['a file of another version is read', file, 'if (next() !== VERSION)', 'if (next() === -1)'],
  ['a file that goes on is read', file, 'if (at !== numbers.length)', 'if (at < 0)'],
  // the packer
  ['every sentence of a program is for the same answer', screens, 'answers[on.Answer.Text]', '1'],
  ['each list shows the first load', screens, 'uint32(slices.Index(screen.Loads, one.Load))', '0'],
  ['empty says nothing', screens, 'text(empty), cells', 'text(""), cells'],
  ['a column shows the first field', screens, 'text(cell.Column.Label.Text), []uint32{p.fieldAt(cell.Column.Field, rows.Rows.Fields)}', 'text(cell.Column.Label.Text), []uint32{0}'],
  ['a question is packed as a form', presses, 'question = 1', 'question = 0'],
  ['no button asks for a right', presses, 'fields |= 1 << at', 'fields |= 0'],
  ['no button asks whether a row can be removed', presses, 'removes = 1', 'removes = 0'],
  ['no form goes on', presses, 'if one.Then != nil {', 'if one.Then != nil && false {'],
  ['every button opens the first form', presses, 'at = slices.Index(p.forms, one.Form)', 'at = 0'],
  ['every button leads to the first screen', presses, 'at = slices.Index(p.screens, one.Screen)', 'at = 0'],
  ['each value is the first that was typed', presses, '[]uint32{fromTyped, uint32(at), 0}', '[]uint32{fromTyped, uint32(at) & 0, 0}'],
  ['each field begins with nothing', presses, 'if field.Start != nil {', 'if false {'],
  ['each loaded value is of the first load', presses, '[]uint32{fromLoaded, uint32(at), ', '[]uint32{fromLoaded, uint32(at) & 0, '],
  ['any value may stand in a paragraph', screens, 'if kind.Kind != "text" {', 'if false {'],
  ['a loaded value in a row is let through', presses, 'if rows != nil {\n\t\t\tp.stop', 'if false {\n\t\t\tp.stop'],
  ['a load that gives nothing is let through', screens, 'len(load.Ask.Procedure.Gives) == 0', 'false'],
  ['a file is of the version before', packed, 'const version = 2', 'const version = 1'],
  ['no answer stands in the contract', procedures, 'bits |= answers[answer]', 'bits |= answers[answer] & 0'],
  ['each procedure is a load', procedures, 'return 1', 'return 0'],
  ['nothing can be missing', procedures, '*one.Item, 1', '*one.Item, 0'],
  ['the program may be as large as it likes', packed, 'len(all) > largest', 'false'],
]

type Ended = { status: number | null; said: string }
const run = (folder: string, command: string, ...words: string[]): Promise<Ended> => {
  const { promise, resolve } = Promise.withResolvers<Ended>()
  const made = spawn(command, words, { cwd: folder, timeout: 120_000 })
  let said = ''
  for (const from of [made.stdout, made.stderr]) from.on('data', (part: Buffer) => { said += part })
  made.on('error', (error) => resolve({ status: 1, said: String(error) }))
  made.on('close', (status) => resolve({ status, said }))
  return promise
}

const copied = (folder: string, isGo: boolean): void => {
  for (const part of ['engine', ...(isGo ? ['src', 'docs', 'grammars', 'testdata', 'main.go', 'go.mod'] : [])]) cpSync(part, join(folder, part), { recursive: true })
}

const wasm = process.env.WASM_TOOLS!
const tested = (folder: string): Promise<Ended> => run(folder, process.execPath, '--test', '--no-warnings', '--test-reporter=tap', 'engine/tests/run.ts')
const named = (said: string): string[] => [...said.matchAll(/^ +not ok \d+ - (.*)$/gm)].map(([, name]) => name)

const failedIn = (said: string): string[] => [...said.matchAll(/^--- FAIL: (\S+)/gm)].map(([, name]) => name)

// The names of the tests that notice, or what went wrong before any of them ran.
const noticed = async (path: string, old: string, other: string): Promise<{ by: string[]; broke: string | null }> => {
  const folder = mkdtempSync(join(tmpdir(), 'cosplay-tries-'))
  try {
    copied(folder, path.endsWith('.go'))
    const text = readFileSync(path, 'utf8')
    if (text.split(old).length !== 2) return { by: [], broke: `${JSON.stringify(old)} doesn’t stand exactly once in ${path}` }
    writeFileSync(join(folder, path), text.replace(old, () => other))
    if (path === wat) {
      const made = await run(folder, wasm, 'parse', wat, '-o', 'engine/build/engine.wasm')
      if (made.status !== 0) return { by: [], broke: made.said }
    }
    const by: string[] = []
    if (path.endsWith('.go')) {
      for (const [from, to] of [['docs/examples/todo', 'todo'], ['testdata/engine/forms', 'forms'], ['testdata/engine/note', 'note']]) {
        const made = await run(folder, 'go', 'run', '.', 'build', from, `engine/build/${to}.program`)
        if (made.status !== 0) return { by: [], broke: made.said }
      }
      by.push(...failedIn((await run(folder, 'go', 'test', './src/...')).said))
    }
    const { status, said } = await tested(folder)
    by.push(...named(said))
    return { by, broke: by.length === 0 && status !== 0 ? said.slice(-600) : null }
  } finally {
    rmSync(folder, { recursive: true, force: true })
  }
}

// Nothing may fail in a copy that is left as it is, or a test would seem to notice what it doesn't.
const clean = mkdtempSync(join(tmpdir(), 'cosplay-tries-'))
copied(clean, true)
const untouched = [await run(clean, 'go', 'test', './src/...'), await tested(clean)]
rmSync(clean, { recursive: true, force: true })
if (untouched.some(({ status }) => status !== 0)) {
  console.log(`the tests fail before anything is changed: ${untouched.map(({ said }) => said.slice(-2000)).join('\n')}`)
  process.exit(1)
}

const left = [...tries]
let missed = 0
const work = async (): Promise<void> => {
  for (let one = left.shift(); one; one = left.shift()) {
    const [what, path, old, other] = one
    const { by, broke } = await noticed(path, old, other)
    if (by.length === 0) missed++
    console.log(by.length > 0 ? `noticed: ${what}. By "${by[0]}"${by.length > 1 ? ` and ${by.length - 1} more` : ''}` : `NOT NOTICED: ${what}${broke === null ? '' : `. It broke before any test ran: ${broke}`}`)
  }
}
await Promise.all(Array.from({ length: Math.max(1, Math.min(6, availableParallelism() - 2)) }, work))
console.log(`${tries.length - missed} of ${tries.length} changes were noticed`)
process.exit(missed === 0 ? 0 : 1)
