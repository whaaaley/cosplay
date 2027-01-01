// Reads the file of a checked program, as docs/file.md lays it out.
export type Type = Readonly<{ isOptional: boolean; of: 'boolean' | 'time' | 'id' | 'text'; least: number; most: number }>
export type Column = Readonly<{ name: string; type: Type }>
export type Gives = Readonly<{ of: 'nothing' } | { of: 'fields'; fields: readonly Column[] } | { of: 'rows'; id: number; limit: number; fields: readonly Column[] }>
// `way` is the byte where the engine finds whether it is a load or an act, with its answers behind it.
export type Procedure = Readonly<{ domain: string; name: string; fails: string; way: number; inputs: readonly Column[]; gives: Gives }>
export type Value = Readonly<{ from: number; place: number; field: number | null }>
export type Lead = Readonly<{ to: number; args: readonly Value[] }>
export type Does = Readonly<{ kind: number; to: number; args: readonly Value[]; next: Lead | null }>
// `right` is the byte where the engine finds what has to be open.
export type Button = Readonly<{ label: string; right: number; does: Does }>
export type Switch = Readonly<{ label: string; field: number; right: number; does: Does }>
export type Cell = Readonly<{ of: 'column'; label: string; field: number } | ({ of: 'switch' } & Switch) | ({ of: 'button' } & Button)>
export type Items = Readonly<{ load: number; empty: string; cells: readonly Cell[] }>
export type Thing = Readonly<({ of: 'button' } & Button) | ({ of: 'items' } & Items) | { of: 'text'; text: string } | { of: 'value'; value: Value }>
export type Part = Readonly<{ text: string } | { param: number }>
export type Screen = Readonly<{ name: string; address: readonly Part[]; heading: string; params: readonly Column[]; loads: readonly Lead[]; says: ReadonlyMap<number, string>; things: readonly Thing[] }>
export type Field = Readonly<{ name: string; label: string; type: Type; start: Value | null }>
export type Form = Readonly<{ name: string; heading: string; isQuestion: boolean; fields: readonly Field[]; button: Button }>
export type File = Readonly<{ procedures: readonly Procedure[]; screens: readonly Screen[]; forms: readonly Form[] }>

// The byte 137, which no text begins with, and the letters cos.
const MARK = 0x736f6389
const VERSION = 2
// As many numbers as a file has at most. `cosplay build` holds it to the same.
const LARGEST = 262144
const TYPES = ['boolean', 'time', 'id', 'text'] as const

export const readFile = (bytes: ArrayBuffer): File => {
  if (bytes.byteLength % 4 !== 0 || bytes.byteLength / 4 > LARGEST) throw new RangeError('this is no file of a program')
  const numbers = new Uint32Array(bytes)
  let at = 0
  const next = (): number => {
    if (at >= numbers.length) throw new RangeError('the file of the program ends too early')
    return numbers[at++]
  }
  const many = <T>(one: () => T): T[] => {
    const length = next()
    if (length > numbers.length) throw new RangeError('the file of the program ends too early')
    return Array.from({ length }, one)
  }
  const text = (): string => many(() => String.fromCodePoint(next())).join('')
  const skip = (count: number): number => {
    const byte = at * 4
    for (let left = count; left > 0; left--) next()
    return byte
  }

  const type = (): Type => {
    const isOptional = next() === 1
    const of = TYPES[next()]
    return of === 'text' ? { isOptional, of, least: next(), most: next() } : { isOptional, of, least: 0, most: 0 }
  }
  const column = (): Column => ({ name: text(), type: type() })
  const gives = (): Gives => {
    const of = next()
    if (of === 0) return { of: 'nothing' }
    return of === 1 ? { of: 'fields', fields: many(column) } : { of: 'rows', id: next(), limit: next(), fields: many(column) }
  }
  const procedure = (): Procedure => ({ domain: text(), name: text(), fails: text(), way: skip(2), inputs: many(column), gives: gives() })
  const value = (): Value => {
    const [from, place, field] = [next(), next(), next()]
    return { from, place, field: field === 0 ? null : field - 1 }
  }
  const lead = (): Lead => ({ to: next(), args: many(value) })
  const does = (): Does => {
    const kind = next()
    const { to, args } = lead()
    return { kind, to, args, next: kind === 0 && next() === 1 ? lead() : null }
  }
  const button = (): Button => ({ label: text(), right: skip(2), does: does() })
  const cell = (): Cell => {
    const of = next()
    if (of === 0) return { of: 'column', label: text(), field: next() }
    if (of === 2) return { of: 'button', ...button() }
    const [label, field, right] = [text(), next(), skip(2)]
    return { of: 'switch', label, field, right, does: { kind: 0, ...lead(), next: null } }
  }
  const thing = (): Thing => {
    const of = next()
    if (of === 0) return { of: 'button', ...button() }
    if (of === 1) return { of: 'items', load: next(), empty: text(), cells: many(cell) }
    return of === 2 ? { of: 'text', text: text() } : { of: 'value', value: value() }
  }
  const part = (): Part => next() === 0 ? { text: text() } : { param: next() }
  const screen = (): Screen => ({
    name: text(),
    address: many(part),
    heading: text(),
    params: many(column),
    loads: many(lead),
    says: new Map(many((): [number, string] => [next(), text()])),
    things: many(thing),
  })
  const form = (): Form => ({
    name: text(),
    heading: text(),
    isQuestion: next() === 1,
    fields: many(() => ({ name: text(), label: text(), type: type(), start: next() === 0 ? null : value() })),
    button: button(),
  })

  if (next() !== MARK) throw new RangeError('this is no file of a program')
  if (next() !== VERSION) throw new RangeError('the file of the program is of another version')
  const file = { procedures: many(procedure), screens: many(screen), forms: many(form) }
  if (at !== numbers.length) throw new RangeError('the file of the program goes on behind its end')
  return file
}
