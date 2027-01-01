# The language

Cosplay describes what people see and do. Roleplay, or another back end with a contract, decides who may do what and what happens.

[`cosplay check`](command.md) knows every word. [The engine](hooks.md) runs those the to-do app needs so far.

## An example

The to-do list of roleplay's drafts, as one screen:

```cosplay
from todos take { listTodos, addTodo, finishTodo, deleteTodo }

screen todos(inside: TodoList.id)
  at: "/lists/{inside}"
  heading: "To-dos"

  const todos = load listTodos(inside)

  main
    button "New to-do" open writeTodo(inside)
    items todo of todos
      empty: "Nothing to do."
      switch finished "Done" act finishTodo(todo.id, finished)
      column title "To-do"
      button "Delete" open dropTodo(todo)

form writeTodo(inside: TodoList.id)
  heading: "New to-do"
  field title "To-do"
  button "Add" act addTodo(inside, title)

confirm dropTodo(todo: listTodos.row)
  heading: "Delete this to-do?"
  button "Delete" act deleteTodo(todo.id)
```

`todos` in the first line is a domain of your own back end, the one you would write in roleplay. The line names which of its procedures this file uses, and [its contract](contract.md) has their types.

### Where state is kept

A program never stores or updates anything by hand. Each kind of state has its place:

| What | Where it is |
| --- | --- |
| What the back end said | `load` keeps it, and asks again after a write that worked, or that found nothing there. After a refusal or an error it doesn't |
| Which page is open | In the address, whose parts are the parameters of the screen |
| What is typed or open | In that form or screen, and gone with it |

When somebody else signs in, what was said and what was typed goes, and the screen loads anew for them. The address stays. There is no word for state that only the browser knows, such as the cart of somebody who isn't signed in.

## How it is written

Blocks go by indentation, two spaces for each level, as in roleplay. A comment starts with `//`.

**A word with a colon describes.** These are `at`, `heading`, `layout`, `menu`, `who`, `empty`, `sort`, `search`, `press` and the settings below `theme`. Each stands at the start of its line, and nowhere without its colon.

**A word without one puts something there or does something.** All other words are of this kind, such as `items`, `button`, `paragraph` and `go`, and none of them ever has a colon.

A field or a parameter can have the name of a word, such as `open` in a chat. The place tells which one is meant: a parameter has its colon inside parentheses, and never at the start of a line.

### What may not be there

`on NotFound` stands for a whole answer: what was asked for isn't there, or this person may not see it.
It holds for what a screen asks with `load` or `follow`, and for a missing article.

In a `follow` the answer can also come later, such as when somebody is taken out of a chat. It then stands in place of the messages.

A single value can be missing in an answer that came. Then an `if` with `Nothing` says what to show, and below it the value is there:

```cosplay
if (link.url == Nothing)
  button "Make a link" act createLink(id)
if (link.url != Nothing)
  paragraph link.url as copyField
```

In a row no `if` is needed. A row that was opened through another one, such as `sender.name`, can always be missing, so this holds for each row:

- a `column` stays empty
- a `press`, `button`, `switch` or `field` that needs the value isn't there. It also needs what the form or question it opens uses of the row

Anywhere else, a value that may be missing has to stand below its `if`, or the program is wrong.

An answer without a line of its own shows what it says: `Refused` its reason, and a failure the text behind `fails`.

### One domain in each file

As in roleplay, everything about one domain stands in one file, and the file has its name: `friends.cos` beside `friends` in the back end. A program is a folder of such files.

- A file can `act` only with procedures of its own domain.
- It can `load` from another one, such as the list of friends to invite, and `go` to a screen of another one. Both are taken by name: `from friends take { listFriends }`. So a screen can't have the name of a procedure of its domain.

### Names

Besides the words of the [dictionary](dictionary.md), three kinds of names can stand in a program.

**Names it introduces:**

- what stands behind `app`, `screen`, `form`, `confirm`, `part` and `const`, and the parameters in their parentheses
- the item behind `items`

**Names it looks up in the contract.** One that isn't there is a mistake, and never a new name:

- the domain behind `from` and the procedures behind `take`. A screen can be taken too, and is looked up in the file of that domain
- types: an id such as `TodoList.id`, the secret of a row such as `ShareLink.token`, a row of a procedure such as `listTodos.row`, and all it gives, `readLink.answer`
- the fields behind `column`, `sort`, `search` and `switch`, and behind a dot. They belong to the row the block is about
- in a form, each `field`: a parameter of the procedure its button asks

`switch finished` shows the field of the row. Behind its `act`, `finished` is the new value. In the same way a `field` is what was typed.

**Names it looks up in Markdown files.** They need no contract:

- `articles` gives a row for each file of a folder. Its fields are `name`, the file's name without its ending, and what stands on top of the files, such as `title` and `date`
- a field counts only when every file of the folder has it. If one lacks it, that file is named as the mistake
- `articles.name` is the type of such a name

**Names it looks up in the layer:** a job behind `use`, a component behind `as`, and a frame behind `layout:`.

## How each word is written

### The whole app

These stand in `app.cos`, beside the [`use` lines](layer.md):

```cosplay
from notes take { notes }

app Notes
  layout: workspace
  menu: notes

theme
  accent: violet
  corners: round
  spacing: compact

ready signIn
  at: "/sign-in"
  heading: "Welcome back"
  then go notes()

use betterAuth for ready
```

- A screen in the menu takes no parameter, since the menu has nothing to hand over.
- Frames, settings and ready screens have their names from [the layer](layer.md#names-of-the-layer).

### A screen

```cosplay
screen change(entry: articles.name)
  at: "/changelog/{entry}"
  who: anyone
  layout: site

  const entries = articles "content/changelog"

  on NotFound "There is no such entry."

  main
    article "content/changelog/{entry}.md"
```

- Without `who: anyone`, one has to be signed in. No other caller can stand there yet.
- Without `layout`, a screen has the frame of `app`, or else `workspace`. It fills only slots that its frame has.
- It needs a `heading`, unless it shows an `article` or a `part`, which bring their own.
- `on` names an answer that something on the screen can give, each once.
- Files are named from the folder of the program. `cosplay check` looks whether each is there, and for a path with a parameter, whether its folder is.
- Which article such a path means is known only once somebody opens the address. If there is none, the answer is `NotFound`.

### What stands in `main` and `aside`

The same can stand in a `section` and below an `if`.

| Written as | Besides |
| --- | --- |
| `button "Save" act editNote(id)` | then `then go notes()`, if it leads somewhere |
| `button "New" open writeNote()` | a form or a question |
| `button "Back" go notes()` | |
| `paragraph "Some text"` | or `paragraph link.url`, and then `as copyField` |
| `picture "content/library.svg" "What it shows"` | |
| `article "content/start.md"` | |
| `section "Title"` | a block. A section has no other in it |
| `card "Title"` | a block of `paragraph`, `picture` and `button` |
| `writeMessage(chat)` | a form in its place, or a `part` |
| `items note of notes` | then `newest`, then `as bubbles`, and a block |

### A list

```cosplay
items member of members
  empty: "Nobody is here."
  search: user.name
  sort: joinedAt newest, user.name
  press: open showMember(member)
  column joinedAt "Since" as relativeTime
  field role "Role" = member.role act setRole(team, member.user.id, role)
```

- `search` takes texts. `sort` takes times, numbers and texts, and `newest` only a time.
- `newest` behind `items` is for articles, and sorts by their `date`, a day such as `2026-01-31` in each of them.
- `press` can `go` somewhere or `open` something.
- A `field` in a row is saved as soon as it changes.

### One thing

```cosplay
screen note(id: Note.id)
  at: "/notes/{id}"
  heading: "Your note"

  const note = load getNote(id)

  on NotFound "There is no such note."

  main
    paragraph note.title
    button "Edit" open editNote(note)

form editNote(note: getNote.answer)
  heading: "Edit note"
  field newTitle "Title" = note.title
  field newBody "Note" = note.body
  button "Save note" act updateNote(note.id, newTitle, newBody)
```

- A `load` whose contract has `gives` and no `rows` gives one thing, and its fields stand behind a dot. One with neither only says `Done`, so a screen has nothing to show of it, and `cosplay build` refuses it.
- What needs it isn't there until it came. In its place the screen says that it loads, or why it can't be had.

### A form and a question

```cosplay
form share(id: Bookmark.id)
  heading: "Share with friends"
  const people = load listFriends()
  field friends "Friends" among people.other as name
  field message "Message" as textArea
  button "Share" act sendShare(id, friends, message)
```

- Behind `=` stands what a field begins with. Without it, it begins empty.
- `among` offers rows, or a row opened in them, by their id. `as` then names the field that is shown. Where the procedure asks for a list, one chooses several.
- A form that is opened needs a `heading`. One that stands in its place doesn't.
- A question is written with `confirm`. It has no fields, and a procedure that removes a row is asked from one alone. That holds too for a row that is used up, such as an invitation.

## The contract

A [contract](contract.md) is a file that describes the procedures of a back end as plain data: their inputs with types and limits, and every answer each can give.

Cosplay checks a program against it, so a request and its answer are typed from the table to the screen.
An answer that no screen handles, or an input that is missing, is a mistake.

Cosplay never sees the database, and the back end never hears of a button.

## What it is for

- Dashboards and other apps behind a sign-in
- Marketing pages
- Blogs, changelogs and documentation

Short text stands in the program. Articles are Markdown files that a screen names.

## The examples

Each is a whole program with its contracts, and `cosplay check` finds nothing in any of them. Four are the front half of roleplay's drafts: to-dos, chat, sharing and teams.

| Program | Its files | What it shows |
| --- | --- | --- |
| Notes | [app](examples/notes/app.cos), [notes](examples/notes/notes.cos) | the menu, the look, signing in, and a sorted list |
| To-do app | [todos](examples/todo/todos.cos) | a list, a switch, a form and a question before deleting |
| Chat room | [chats](examples/chat/chats.cos), [friends](examples/chat/friends.cos) | messages that arrive by themselves |
| Sharing bookmarks | [shares](examples/sharing/shares.cos), [links](examples/sharing/links.cos), [bookmarks](examples/sharing/bookmarks.cos) | choosing several people, and a page for visitors without an account |
| Teams | [teams](examples/teams/teams.cos), [bookmarks](examples/teams/bookmarks.cos) | a role that is changed in place |
| A public site | [home](examples/site/home.cos), [changelog](examples/site/changelog.cos), [guide](examples/site/guide.cos) | marketing, a changelog and documentation |

Teams needs two lists that roleplay's drafts don't have yet, `listTeams` and `listMembers`. What its contract says of them is a guess.
