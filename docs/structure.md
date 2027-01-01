# How it is built

Roleplay leads and cosplay follows: in its words, in what the contract says and in how it is built.

The folders follow [roleplay](https://github.com/whaaaley/roleplay), so whoever knows one finds their way in the other.
Each folder in `src/` is one module, and works without those further down.

| Module | What it does | In roleplay |
| --- | --- | --- |
| `words` | The table of words | the same |
| `tree` | What a program looks like once it is read | the same |
| `reader` | Turns a file into a tree | the same |
| `files` | Reads the files of a program | the same |
| `layer` | Knows the tools and their jobs | none |
| `command` | Does what `check` says | none |
| `contract` | Reads what a back end offers | none |
| `program` | Screens, forms and lists, with their names resolved | tables and procedures |
| `checker` | Finds mistakes before anything runs | the same |

The two projects share no code.

The engine that runs a program, and the hooks it asks through, come next. They get the folder `engine/`, as in roleplay. The glue behind the hooks is in [wardrobe](https://github.com/whaaaley/wardrobe).
