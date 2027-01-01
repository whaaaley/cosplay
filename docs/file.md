# The file of a program

`cosplay build` checks a program and writes it to one file, which the [engine](structure.md#the-engine) runs.

```sh
cosplay build docs/examples/todo todo.program
```

The file isn't code. It says what the program says, as numbers, so one engine runs them all.

## What it can hold so far

What the to-do app needs, and a screen about one thing: a screen with an address, a heading, any number of `load`, and in `main` any number of `button`, `items` and `paragraph`. In a row, `column`, `switch` and `button`. A `form` and a `confirm` with texts to type, which can begin with a value. Values are texts, ids, times and booleans, each of them `optional` or not.

A `load` gives rows, or one thing such as a note. A `paragraph` shows a text of the program or a value that is one.

A press in a row can't need a value that can be missing there, nor one of a thing that the screen loaded, and a list without `empty` says "Nothing here."

All else is refused with its place, such as `chats.cos:9:20: the engine doesn't know follow yet`. Nothing is left out without a word, but for the `use` lines: they are for [the glue](hooks.md#starting-an-app).

## How it is laid out

A row of whole numbers of 32 bits, the smallest byte first, as in [roleplay](https://github.com/whaaaley/roleplay/blob/main/docs/file.md#how-it-is-laid-out). Nothing in it points to another place, so it is read from front to back. It has at most 262,144 numbers, which is 1 MiB.

- **A list** is how many there are, and then each of them.
- **A text** is a list of its characters, each as its number in Unicode.
- **A place** counts from 0.

### Procedures and types

| Part | What stands there |
| --- | --- |
| file | the mark of these files, which is 1936679817, or the byte 137 and the letters `cos`, and no text begins so, the version of this layout, which is 2, the list of procedures, the list of screens, the list of forms |
| procedure | its domain, its name, the text of `fails`, 0 for `load` or 1 for `act`, its answers, the list of its inputs, and what it gives |
| answers | one number: 1 for `NotFound`, 2 for `Refused`, 4 for `SignedOut`, 8 for `AlreadyDone`, added up |
| what it gives | 0 for nothing, 1 and a list of fields, or 2 with the place of the row's id, the most rows at once and the list of fields |
| input or field | its name and its type |
| type | 1 if it is `optional` and else 0, and then 0 for a boolean, 1 for a time, 2 for an id, or 3 for a text with its shortest and longest length |

### Screens

| Part | What stands there |
| --- | --- |
| screen | its name, the list of the parts of its address, its heading, the list of its parameters, each a name and a type, the list of what it loads, each the place of a procedure and the list of values, the list of its own sentences, the list of things |
| part of an address | 0 and a text, or 1 and the place of a parameter |
| sentence | the number of an answer, as above, and the text |
| thing | 0 and a button, 1 with the place of a load, the text behind `empty` and the list of cells, 2 and a text, or 3 and a value to show as a text |
| cell | 0 with a label and the place of a field, 1 and a switch, or 2 and a button |

## What stands in a row, and behind a press

| Part | What stands there |
| --- | --- |
| switch | its label, the place of its field, its rights, the place of the procedure, the list of values |
| button | its label, its rights, and what it does |
| what it does | 0 with the place of a procedure, the list of values, and 0, or 1 with the place of the screen it goes to then and a list of values for it. 1 to open a form, 2 to go to a screen, each with its place and the list of values |
| form | its name, its heading, 1 for a question and else 0, the list of its fields, and its button |
| typed field | its name, its label, its type, and 0, or 1 and the value it begins with |
| value | where it comes from, a place there, and 0 or one more than the place of a field in it. 0 is a parameter, 1 the row, 2 what was typed, 3 what a switch was turned to, 4 what was loaded, by the place of its `load` in the screen |

### Rights

A right is two numbers: the fields that have to be open to change, one bit for each, with bit 0 for the first field of the row, and 1 if the row has to be open to removal. So a row has at most 32 fields. Outside of a row both are 0.

The program doesn't name them. They follow from the contract: a button that asks a procedure which edits `finished` is there only for who may edit `finished`. A button that opens a form has the rights of what that form asks.

## What the engine decides

It gets numbers and gives numbers. It never looks at a value, keeps nothing between two calls, and no instruction in it writes to its memory.

| Call | Asked | Says |
| --- | --- | --- |
| `stands` | the place of a right, what this person may do | whether the button or switch is there |
| `listed` | what came of a `load`, whether there are rows | "Loading", a sentence, the text of `empty`, or the rows. One thing counts as one row |
| `pressed` | what it is, whether its request runs, whether all that was typed fits | nothing, say what is wrong, send, open or go |
| `came` | the procedure, what came, whether the visit that sent it is still the one on the screen | what is said, and what follows: close, ask again, go on, offer to try again |

The engine is 407 bytes, and the file of the to-do app 518 numbers, which is 2,072 bytes. A note with its form and a list takes 982 numbers, as in `testdata/engine/note`. Measured on January 1, 2027, with `scripts/engine`.

The driver in `engine/hooks/drive.ts` carries this out. It keeps the values, holds each reply against its type, and turns answers into the numbers above.
