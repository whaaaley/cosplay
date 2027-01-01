# Dictionary

Every word of the language, as a draft. A name is one word, written together in camel case, as in roleplay.

## Screens and what they ask for

| Word | What it means |
| --- | --- |
| `app` | The whole app: its name, its layout and its menu. |
| `screen` | One page. Its parameters come from the address. |
| `at` | The address of a screen. Each part is a parameter or made of plain letters, digits and `- _ . ~`, so every framework finds it. |
| `layout` | The frame a screen sits in. The frame names its slots. |
| `menu` | The screens in the menu, in order. |
| `main` | The slot for the main content. |
| `aside` | The slot beside it. It can stay empty. |
| `heading` | The title of a screen, a form or a question. |
| `load` | Asks a procedure that only reads, and asks again when something changed. |
| `act` | Asks a procedure that writes, once for each press. |

## What stands on a screen

| Word | What it means |
| --- | --- |
| `items` | Shows rows, with loading, errors and more rows on demand. |
| `column` | One field of each row, with its label. |
| `sort` | The columns to sort by. The first one is how it starts. |
| `search` | The fields a typed search looks in. |
| `empty` | What stands there when there are no rows. |
| `press` | What happens when a row is pressed. |
| `button` | A button, with its label and what it does. |
| `switch` | Turns one field on or off at once. |
| `form` | Asks for the input of one procedure. |
| `field` | One input. Its limits come from the contract. |
| `confirm` | Asks first. Everything that removes a row has to go through it. |
| `paragraph` | A line of plain text. |

## What happens, and who builds it

| Word | What it means |
| --- | --- |
| `then` | What happens once it worked, behind what was asked. |
| `open` | Opens a form or a question. |
| `go` | Goes to another screen. |
| `as` | Which component shows or asks for a value. |
| `part` | A piece written by hand in the framework, with typed input. |
| `ready` | A whole screen that comes finished from the library. |
| `theme` | The settings of the design system. |

## What the examples added

| Word | What it means |
| --- | --- |
| `follow` | Asks a procedure that streams, and stays open. Older rows come as one scrolls back. |
| `on` | What stands there instead when the answer is another one, such as `NotFound`. |
| `among` | The rows a field lets one choose from. |
| `section` | A part of a page with a heading of its own. |
| `card` | A short piece beside others like it. |
| `picture` | An image, and what it shows in words. |
| `article` | The text of one Markdown file. |
| `articles` | The Markdown files of a folder, as rows. |

## Shared with roleplay

Roleplay comes first. Cosplay takes a word from it wherever one fits, with the meaning it has there, and never the other way round.
A word that roleplay uses for something else can't be used here. A test holds both rules.

| Shared word | What it means in both |
| --- | --- |
| `from` | On top of a file: where names are taken from. |
| `take` | The names taken, in braces. |
| `use` | Names the tool that does a job. |
| `for` | Behind `use`: which job. |
| `const` | Gives a value a name. It never changes. |
| `of` | Stands between one item and its list. |
| `newest` | Latest first. |
| `who` | Which caller may use it. Without it, a screen asks for a sign-in. |
| `anyone` | Nobody has to be signed in. |
| `NotFound` | It isn't there, or you may not see it. |
| `if` | Does its block when the condition holds. Here the block shows something. |
| `Nothing` | No value. It is asked for by a comparison that stands alone. |
