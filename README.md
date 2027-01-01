<h1 align="center">cosplay</h1>

<p align="center">
  <a href="https://github.com/whaaaley/cosplay/actions/workflows/release.yaml"><img src="https://github.com/whaaaley/cosplay/actions/workflows/release.yaml/badge.svg" alt="Release"></a>
  <a href="https://pkg.go.dev/github.com/whaaaley/cosplay"><img src="https://pkg.go.dev/badge/github.com/whaaaley/cosplay.svg" alt="Go Reference"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/MIT-blue" alt="License: MIT"></a>
</p>

**Dress the part.**

**An app should outlive the tools it runs on.** Cosplay exists to keep the two apart: the logic of your program on one side, and the frameworks, components and libraries that carry it out on the other. What your app does is written once. What it runs on can come and go.

Cosplay is a small language for front ends. A program says what people see and do, and names no framework in any screen. An engine runs it, and asks for everything else through a few hooks: draw this, load that, send this, go there.

Whatever answers a hook can be replaced. The glue for each tool is in [wardrobe](https://github.com/whaaaley/wardrobe), so when a tool changes, only its glue follows and your program stays as it is.

It does for front ends what [roleplay](https://github.com/whaaaley/roleplay) does for back ends, and works with it.

**It is early.** This is a new start. The words of the language are there, a command that checks programs, and an engine that runs the to-do app. In wardrobe, Vue, React and Svelte draw it in a browser. Versions up to v0.8.0 were a compiler, and nobody works on them any more.

## Background

Most of a page's code connects one thing to the next: loading, errors, forms and dialogs.
None of that is about Vue or React, yet it is written in their terms, so changing the framework means writing the app again.

A field takes its limits from the back end, such as a text of 1 to 200 characters, so what doesn't fit is said before it is sent. In roleplay [limits are part of the type](https://github.com/whaaaley/roleplay/blob/main/docs/functions.md#limits-are-part-of-the-type).

- [The language](docs/language.md), with an example
- [The contract](docs/contract.md): what a back end says about itself
- [Dictionary](docs/dictionary.md): every word
- [The layer](docs/layer.md): which tools can be swapped
- [The command](docs/command.md): how a program is checked and built
- [The hooks](docs/hooks.md): what the engine asks of a tool, for whoever writes glue
- [The file](docs/file.md): what the engine reads
- [Structure](docs/structure.md): the modules, as in roleplay

## Install

You need Go 1.27 or newer:

```sh
git clone https://github.com/whaaaley/cosplay
cd cosplay
go build -o build/cosplay .
```

## Usage

A program is a folder with its `.cos` files and the [contracts](docs/contract.md) of its back end. Check the to-do app:

```sh
build/cosplay check docs/examples/todo
```

## Project structure

```
docs/      the language, and the examples
engine/    what runs a program, and the hooks it asks through
grammars/  the colors of the language, for editors and timbre
scripts/   the checks
src/       the reader and the checker, one module in each folder
testdata/  programs that only the tests need
main.go    the command
```

## Testing instructions

```sh
scripts/check lint  # the rules and the file names
scripts/check test  # the tests, and the engine on Linux
scripts/check cov   # how much the tests reach
```

`scripts/engine` tries the engine alone. It needs Node and [wasm-tools](https://github.com/bytecodealliance/wasm-tools). `scripts/tries` breaks the code on purpose in many ways, and looks whether a test notices each.

## Code style

- A word of the language is added to `src/words` and to `docs/dictionary.md` in the same commit. A test compares them.
- A new module gets the folder name roleplay has for it, where there is one.
- [docs/ignored-errors.md](docs/ignored-errors.md) says why each error we pass over is safe.

## Contributing

Each commit is one Conventional Commits line. Run `git config core.hooksPath .hooks` once per clone to have it checked.

## License

[MIT](LICENSE)
