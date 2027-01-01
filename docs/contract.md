# The contract

A contract says what a back end offers, as plain data. Cosplay checks each program against it.

Roleplay's compiler is to write it one day. Until then it is written by hand, and the format can still change: what the back end says about itself is for roleplay to decide.

## An example

There is one file for each file of procedures, with the same name. `from todos take { addTodo }` looks for `addTodo` in `todos.json`:

```json
"addTodo": {
  "asks": "act",
  "input": [
    { "name": "inside", "type": { "id": "TodoList" } },
    { "name": "title", "type": { "text": [1, 200] } }
  ],
  "gives": { "id": { "id": "Todo" }, "title": { "text": [1, 200] }, "finished": "boolean" },
  "answers": ["Refused", "SignedOut", "AlreadyDone"],
  "adds": ["Todo"],
  "fails": "Failed to add the to-do."
}
```

Around it stands `{ "version": 1, "procedures": { … } }`. [The to-do app's contract](examples/todo/todos.json) is a whole one.

## What a procedure says

| Key | What it says | Left out |
| --- | --- | --- |
| `asks` | `load` if it only reads, `act` if it writes, `follow` if it streams | never |
| `input` | Each parameter with its type, in the order a call gives them | it takes nothing |
| `gives` | The fields that come back | see below |
| `rows` | A list comes back: `of` names the table, `fields` what each row has, `limit` how many come at once | see below |
| `answers` | Which others can come: `NotFound`, `Refused`, `SignedOut`, `AlreadyDone` | none of them can |
| `adds`, `removes` | The tables it adds rows to or removes rows from | none |
| `edits` | The tables it changes, each with the fields | none |
| `fails` | What people read when it fails | never |

- `gives` and `rows` never stand together. With neither, `Done` comes back.
- A `follow` always has `rows`. A `load` or a `follow` has no `adds`, `edits`, `removes` or `AlreadyDone`.
- Each row of `rows` comes with the rights this person has on it. Together with `edits` and `removes`, that tells which buttons to show.
- A list can be shown without an id in its rows. A switch or button of a row that acts by itself needs the id of that row, whatever its field is called, since what came of a press belongs to one row.

### What the writes are for

`removes` also names tables whose rows go along with another one. So cosplay knows what has to go through a `confirm`.

## What is always so

No contract lists these, since they never differ:

- "Failed" and "not known" can come from every procedure.
- Whatever has `rows` also gives `next`: the place where the list goes on, or nothing at its end.
- It takes `after`, to go on from there. A `follow` also takes `steps`, from 1 to 10. Both together are refused: who asks for older rows with `after` leaves `steps` out. So no parameter of these can be called `after` or `steps`.

### What comes with each other answer

| Answer | What it holds |
| --- | --- |
| `NotFound`, `SignedOut` | nothing |
| `Refused` | its reason, a text for people |
| `AlreadyDone` | `rows`, each with the `table` and `id` of a row that the first request added, as far as this person may read it |
| Failed | the text behind `fails` |
| Not known | nothing, and the request can be sent again as it was |

## Types

| Written as | Means |
| --- | --- |
| `"boolean"`, `"time"`, `"file"` | as in roleplay |
| `{ "text": [1, 200] }` | a text with its shortest and longest length |
| `{ "number": [0, 100] }` | a whole number with its smallest and largest. `1e2` and `100.0` mean 100 |
| `{ "id": "Todo" }` | the id of a row of this table |
| `{ "secret": "Invite" }` | the secret of a row, such as the one in a link somebody was sent. Only in `input`, since no answer ever gives one |
| `{ "one": ["reader", "editor"] }` | one value of an enum |
| `{ "list": { "id": "User" }, "most": 50, "least": 1 }` | several of a type. Both numbers are always there |
| `{ "fields": { "name": { "text": [1, 50] } } }` | another row, opened |
| `{ "optional": "time" }` | the value, or nothing |

### Sending a request again

Each press of an `act` draws a request number. Whoever tries again after "not known" sends the same number, the same input and the same login, so nothing is written twice. A new press draws a new number.

- After another login nothing is sent again.
- A number older than a day is refused.
- After "failed" nothing was written, so a new number is right.

### How limits are counted

Input is checked before it is sent, in the same way as in the back end and in the same order:

1. A list is counted as it came. Then a list of ids drops its doubles, and any other list keeps them.
2. In a text, spaces at both ends are cut off: the 25 characters that Unicode calls White_Space, which aren't those of JavaScript's `trim`.
3. A text with the character U+0000 or half a surrogate pair is refused.
4. Its length is counted in code points, and not as JavaScript's `length`. An emoji of one code point counts once.
5. A number is whole and lies between -9007199254740991 and 9007199254740991, as do its limits.

## Mistakes

All of them come at once, one line each, with the place, in the order they stand in the file:

```
todos.json: addTodo.input.title: a text needs its shortest and longest length, as in { "text": [1, 200] }
todos.json: deleteTodo.asks: "delete" isn't one of load, act and follow
```

In a procedure:

- a key that isn't in the table above, or one that stands there twice
- no `asks` or `fails`, or a `fails` without any text
- a parameter without a name or a type, or two with the same name
- `gives` together with `rows`, or a `follow` without `rows`
- `rows` without `of`, `fields` or a `limit` of at least 1, or with a parameter called `after` or `steps`
- a `load` or a `follow` that writes or has `AlreadyDone`
- an answer that isn't one of the four, or stands there twice

In a type:

- a kind that isn't in the table, or two kinds at once
- limits that are missing, in the wrong order, not whole or too large
- a length below 0
- a `secret` anywhere but in `input`

Besides these, a `version` other than 1.

If the file isn't JSON, there is one line with the line and column where it breaks.
