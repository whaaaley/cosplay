# The command

```
cosplay check [files, folders]
```

`check` looks for mistakes.

A folder is one program: its `.cosplay` files, the [contract](contract.md) of each domain they take from, such as `todos.json`, and the articles and pictures they name. A single file is checked with the folder it stands in. Without either, it takes the folder it runs in.

## What it says

A clean `check` means that nothing wrong was found, and it is no proof.

Each mistake is one line, with its place and what to do. All of them come at once:

```
todos.cosplay:17:27: deleteTodo removes a row, so it has to be asked from a confirm
todos.cosplay:22:20: addTodo also needs title: text(1 to 200)
2 problems in 1 file
```

When all is right, it says `1 file, no problems`.

| Exit status | Meaning |
| --- | --- |
| 0 | Everything is right |
| 1 | A program has a mistake |
| 2 | The command is wrong, or there is no program in the folder |
