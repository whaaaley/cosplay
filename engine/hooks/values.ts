// Holds what was typed and what came back against the types of the contract. Nothing goes on that doesn't fit.
import type { Column, Procedure, Type, Value } from './file.ts'

// A row as it came: its id, its values in the order of the file, and what this person may do with it. Bit 0 of `edit` is the first field.
export type Row = Readonly<{ id: string; values: readonly unknown[]; edit: number; remove: number }>
// One thing that is no row is kept as a page with that alone.
export type Page = Readonly<{ rows: readonly Row[]; next: string | null }>
// What came back: the number that the engine takes, and what belongs to it.
export type Reply = Readonly<{ came: number; reason: string; page: Page | null }>

export const [NOT_FOUND, REFUSED, SIGNED_OUT, ALREADY_DONE, FAILED, UNKNOWN] = [1, 2, 4, 8, 16, 32]
export const nobodyKnows: Reply = { came: UNKNOWN, reason: '', page: null }

// What the names of a program stand for where something is pressed.
export type Scope = Readonly<{ params: readonly unknown[]; row: readonly unknown[]; typed: readonly unknown[]; turned: unknown; loaded: readonly (readonly unknown[] | null)[] }>

// Without a field, a row or a thing stands for all its values, and a form can be opened with it.
export const valueOf = ({ from, place, field }: Value, { params, row, typed, turned, loaded }: Scope): unknown => {
  if (from === 1) return field === null ? row : row[field]
  if (from === 2) return typed[place]
  if (from === 3) return turned
  const whole = from === 4 ? loaded[place] : params[place]
  return field === null ? whole : (whole as readonly unknown[])[field]
}

const isObject = (value: unknown): value is Record<string, unknown> => typeof value === 'object' && value !== null && !Array.isArray(value)
const isText = (value: unknown): value is string => typeof value === 'string' && value !== ''
// A text is measured in characters, so an emoji of one counts once.
const canBeSaved = (value: string): boolean => value.isWellFormed() && !value.includes('\0')
const isWithin = ({ least, most }: Type, value: string): boolean => {
  const size = [...value].length
  return size >= least && size <= most
}

export const fits = (type: Type, value: unknown): boolean => {
  if (value === null) return type.isOptional
  if (type.of === 'boolean') return typeof value === 'boolean'
  if (type.of !== 'text') return isText(value)
  return typeof value === 'string' && canBeSaved(value) && isWithin(type, value)
}

// The 25 characters that Unicode calls White_Space, which aren't those of trim.
const space = '[\\u0009-\\u000D\\u0020\\u0085\\u00A0\\u1680\\u2000-\\u200A\\u2028\\u2029\\u202F\\u205F\\u3000]+'
const around = new RegExp(`^${space}|${space}$`, 'g')

// What was typed, as the back end takes it, or what is wrong with it.
export const measured = (type: Type, text: string): { value: string | null; wrong: string | null } => {
  const value = text.replace(around, '')
  if (value === '' && type.isOptional) return { value: null, wrong: null }
  if (!canBeSaved(value)) return { value, wrong: 'This holds a sign that can’t be saved.' }
  return { value, wrong: isWithin(type, value) ? null : `This needs ${type.least} to ${type.most} characters.` }
}

const fitsAll = (fields: readonly Column[], value: Record<string, unknown>): boolean => fields.every(({ name, type }) => fits(type, value[name]))

const pageOf = (gives: Extract<Procedure['gives'], { of: 'rows' }>, { rows, next }: Record<string, unknown>): Page | null => {
  if (!Array.isArray(rows) || rows.length > gives.limit || !(next === null || isText(next))) return null
  const made: Row[] = []
  for (const row of rows as unknown[]) {
    if (!isObject(row) || !fitsAll(gives.fields, row) || !isObject(row.can)) return null
    const { edit, remove } = row.can
    if (!Array.isArray(edit) || typeof remove !== 'boolean') return null
    const open = gives.fields.reduce((bits, { name }, at) => edit.includes(name) ? bits | 1 << at : bits, 0)
    made.push({ id: String(row[gives.fields[gives.id].name]), values: gives.fields.map(({ name }) => row[name]), edit: open, remove: Number(remove) })
  }
  return new Set(made.map(({ id }) => id)).size === made.length ? { rows: made, next } : null
}

// An earlier try has added these. docs/contract.md says what belongs to each.
const areRows = (rows: unknown): boolean => Array.isArray(rows) && rows.every((row) => isObject(row) && isText(row.table) && isText(row.id))

const numbers: Record<string, number> = { NotFound: NOT_FOUND, SignedOut: SIGNED_OUT, AlreadyDone: ALREADY_DONE, Failed: FAILED }

// A reply that doesn't fit the contract is as good as none.
export const replyOf = ({ gives }: Procedure, reply: unknown): Reply => {
  if (!isObject(reply) || typeof reply.answer !== 'string') return nobodyKnows
  const { answer, reason } = reply
  if (answer === 'Refused') return isText(reason) ? { came: REFUSED, reason, page: null } : nobodyKnows
  if (answer === 'AlreadyDone' && !areRows(reply.rows)) return nobodyKnows
  if (Object.hasOwn(numbers, answer)) return { came: numbers[answer], reason: '', page: null }
  if (gives.of === 'nothing') return answer === 'Done' ? { came: 0, reason: '', page: null } : nobodyKnows
  if (answer !== 'Worked') return nobodyKnows
  if (gives.of === 'fields') {
    const one = { id: '', values: gives.fields.map(({ name }) => reply[name]), edit: 0, remove: 0 }
    return fitsAll(gives.fields, reply) ? { came: 0, reason: '', page: { rows: [one], next: null } } : nobodyKnows
  }
  const page = pageOf(gives, reply)
  return page === null ? nobodyKnows : { came: 0, reason: '', page }
}
