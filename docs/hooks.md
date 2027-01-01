# The hooks

The engine runs a program and asks for everything else through four hooks. This page says what each is asked and what it promises. The glue that answers them is in [wardrobe](https://github.com/whaaaley/wardrobe).

`engine/hooks/interface.ts` has the same as types, and `engine/tests/promises.ts` holds any tool to it.

## Starting an app

```sh
cosplay build docs/examples/todo todo.program
```

```ts
import { start } from './engine/hooks/drive.ts'

const app = start(engine, file, { draw, load, act, go }, 'mia')
app.login('dan')  // somebody else signed in, or null for a visitor
app.stop()
```

- `engine` is `engine.wasm` as a compiled `WebAssembly.Module`, the same for every app. `file` holds the bytes of [the built program](file.md).
- The last part names who is signed in and how they came in. When that changes, the app says so with `login`, and the address stays.
- The tools are chosen here. The `use` lines of a program aren't in its file, so one file runs with any tools.

`start` throws when the file isn't one of this version. Later, what goes wrong with a request or an address stands on the screen.

An error of `draw` itself can't, so it becomes an uncaught error of the page, at the first drawing and at any later one. The app sees it where it sees all others, in the browser's `error` event, and the next change is drawn again.

## The four hooks

| Hook | Asked | Gives |
| --- | --- | --- |
| `draw(screen, tell)` | to show this screen, and to call `tell` when somebody does something | nothing |
| `load(request)` | to get rows, or one thing | the reply |
| `act(request)` | to send what somebody pressed for | the reply |
| `go.open(address)` and `go.watch(tell)` | to open an address, and to say which one is open | a function that ends the watching |

A tool decides nothing. It doesn't ask twice by itself, keeps no reply for later, and hides nothing.

### The hook `draw`

It gets the whole screen as plain data, each time something changed.

**Promise:** what is seen is what the newest screen says, all of it and nothing else. `tell` is called once for each thing somebody did, with the id that stands at it, and never without them.

| The event | When |
| --- | --- |
| `{ kind: 'press', id }` | a button |
| `{ kind: 'turn', id, isOn }` | a switch, with the side it was turned to |
| `{ kind: 'type', id, text }` | a field, with all that stands in it now |
| `{ kind: 'close', id }` | the form or question was left, such as with Escape |

An id belongs to one visit: another login or another address gives every id anew. So a press that comes late never meets a button of the next screen. An id that isn't there any more does nothing.

Ids stay the same from one drawing to the next. So a list can be told to keep its rows, and a field keeps what is being typed.

### The hook `load`

```json
{ "domain": "todos", "procedure": "listTodos", "input": { "inside": "l1" }, "after": null }
```

`after` is `null`, or the place where a longer list goes on.

**Promise:** the reply is what the back end said to this request, asked now and as the person who is signed in. When there is no reply it throws.

### The hook `act`

The same with a `number` in place of `after`, a UUID.

**Promise:** the request is sent at most once for each call, with its number. What it gives is what the back end said. `{ "answer": "Failed" }` means that surely nothing was stored. When nobody can tell, it throws.

The engine then offers "Try again", which sends the same number. The back end writes once for each number, so nothing is stored twice.

### The hook `go`

**Promise:** `watch` tells the address that is open at once, and again each time it changes, whoever changed it. `open` changes it as a link would, so that going back works. An address is the path, such as `/lists/l1`.

## What a screen is

A screen says what things are for, and never how they look. So another set of components needs no change here.

```json
{ "heading": "To-dos", "says": null, "things": [], "window": null }
```

A button, and a row of a list:

```json
{ "kind": "button", "id": "1/0", "label": "New to-do", "isBusy": false }
```

```json
{
  "id": "1/1/t1",
  "says": null,
  "cells": [
    { "kind": "switch", "id": "1/1/t1/0", "label": "Done", "isOn": false, "isBusy": false },
    { "kind": "text", "text": "Milk" }
  ]
}
```

| What | Holds |
| --- | --- |
| screen | `heading`, what it `says`, `things`, and the `window` that is open, or `null`. A thing is a `button`, a `list`, a `text` or a `says` |
| text | a `text`, as a paragraph |
| says | a `text` that tells how something stands, in the place where that would be, such as "Loading". It is read out to somebody who can't see it |
| button | `label`, and `isBusy` while it rests, such as while its request runs. It can't be pressed then |
| list | `columns` with a heading each, which is empty above buttons, and `rows`. Without a row there are no columns either. `more` is a button, or `null` at the end |
| row | one cell for each column. A cell is a `text`, a `switch`, a `button`, or `nothing` where this person may not do it |
| window | `heading`, `isQuestion`, `fields`, `button`, `cancel`, and what it `says` |
| field | `label`, the `text` in it, and what is `wrong` with it, or `null` |
| `says` | a sentence, and `again` with a button where the same can be sent again. At a list it stands above the rows, or in their place |

## What happens then

| What came back | What the screen does |
| --- | --- |
| A list is asked for the first time | "Loading" stands at the list |
| No rows | The text behind `empty` |
| One thing is asked for the first time | "Loading" stands where the first that needs it would be: a paragraph that shows it, or a button that hands it over. Nothing else that needs it is there. Where one button needs two things, each says how it stands |
| `NotFound` or `SignedOut` for a list or one thing | A sentence in place of the rows or the thing |
| `Worked`, `Done` or `AlreadyDone` for a press | A form or question closes, and all that was loaded is asked for again. The old stands there until the new came |
| `SignedOut` for a press | "You are signed out." stands where it was pressed, and a switch goes back |
| `Refused` | The reason stands where it was pressed, and a switch goes back |
| `NotFound` for a press | "This isn’t there anymore.", and all is asked for again. For a row it stands above the list, and for a form or question inside of it |
| `Failed` for a press | The text behind `fails` stands where it was pressed, and a switch goes back |
| `Failed`, or no reply, for a `load` | The text behind `fails` stands in place of the rows or the thing, also when older ones stood there. They are gone then, and so is what needs them |
| No reply to `act`, so nobody knows | "We don’t know whether this worked.", with "Try again", and all is asked for again, to show what is stored |
| A reply that doesn't fit the contract | The same as `Failed` for a `load`, and as not known for a press |

### Another login or address

It takes away all that was loaded, typed and open, and a reply for the visit before isn't shown, also when somebody comes back to the same address. If it was a write, all that the new screen loaded is asked for again once it is done.

### What was typed

A field is measured as the back end does it: spaces at both ends go, and then its characters are counted. If it doesn't fit, a sentence stands at the field and nothing is sent.

### A form that begins with stored values

It takes them as they are when it opens, and a value that is missing begins empty. What is loaded later leaves an open form alone.

The button that opens such a form rests while anything is being sent, and while its values are asked for again. So nobody saves an old value over the one they just stored.

A row can still change after the form has opened: on another device, by another person, or by a write that arrives after its reply was given up. Saving then puts the old values back. Only a back end can notice that, and [none does yet](https://github.com/whaaaley/cosplay/issues/3).

### Addresses

An address that no screen has shows "There is no such page.", and one that `go` can't open "This page couldn’t be opened."
