# The command

```
cosplay check [files, folders]
cosplay build <program> <file>
```

`check` looks for mistakes. `build` does the same for one program, and then writes [its file](file.md) for the engine. If something is wrong, it writes nothing. The name of the file ends in `.program`. One that it built before is written anew, and no other file is touched.

A folder is one program: its `.cos` files, the [contract](contract.md) of each domain they take from, such as `todos.json`, and the articles and pictures they name. A single file is checked with the folder it stands in. Without either, it takes the folder it runs in.

## What it says

A clean `check` means that nothing wrong was found, and it is no proof.

Each mistake is one line, with its place and what to do. All of them come at once:

```
todos.cos:17:27: deleteTodo removes a row, so it has to be asked from a confirm
todos.cos:22:20: addTodo also needs title: text(1 to 200)
2 problems in 1 file
```

When all is right, `check` says `2 files, no problems`, and `build` says `wrote 518 numbers into todo.program`.

A program without any screen is a mistake too: `app.cos:1:1: this program has no screen, so there is nothing to show`. It comes when `.cos` files are there and none of them has a screen, such as when the file with the screen was forgotten. Without an `app.cos` it names the first file there is. A folder without any `.cos` file holds no program, which ends with 2.

`build` also stops at a word that is right but that the engine can't run yet, with its place: `chats.cos:9:20: the engine doesn't know follow yet`.

| Exit status | Meaning |
| --- | --- |
| 0 | Everything is right |
| 1 | A program has a mistake, or a word the engine doesn't know yet |
| 2 | The command is wrong, there is no program in the folder, or the file can't be written or is another one |
