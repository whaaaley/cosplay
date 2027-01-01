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
| `layer` | Knows the jobs that tools do | none |
| `command` | Does what `check` and `build` say | none |
| `contract` | Reads what a back end offers | none |
| `program` | Screens, forms and lists, with their names resolved | tables and procedures |
| `checker` | Finds mistakes before anything runs | the same |
| `packed` | Writes a checked program as the numbers of its file | the same |

The two projects share no code.

## The engine

```
engine/engine.wat          decides what stands on a screen and what follows, for every program
engine/hooks/interface.ts  the four hooks with their promises
engine/hooks/drive.ts      carries what the engine decides to the hooks, and their answers back
engine/hooks/file.ts       reads the file of a program
engine/hooks/values.ts     holds what was typed and what came back against its type
engine/hooks/safe.ts       gives what went wrong as a value
```

Two files of tests are made to be read:

```
engine/tests/promises.ts   holds any tool to the promises
engine/tests/run.ts        presses and reads the to-do app
```

The names are roleplay's. [The file](file.md) says what the engine reads, and [the hooks](hooks.md) what it asks for. The glue behind the hooks is in [wardrobe](https://github.com/whaaaley/wardrobe), as roleplay's is in [backstory](https://github.com/whaaaley/backstory).
