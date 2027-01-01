<h1 align="center">cosplay</h1>

<p align="center">
  <a href="https://github.com/whaaaley/cosplay/actions/workflows/release.yaml"><img src="https://github.com/whaaaley/cosplay/actions/workflows/release.yaml/badge.svg" alt="Release"></a>
  <a href="https://pkg.go.dev/github.com/whaaaley/cosplay"><img src="https://pkg.go.dev/badge/github.com/whaaaley/cosplay.svg" alt="Go Reference"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/MIT-blue" alt="License: MIT"></a>
</p>

**Dress the part.**

Cosplay is a small language for front ends, with hooks. A program says what people see and do. An engine runs it, and asks tools through its hooks for everything else.

It pairs with [roleplay](https://github.com/whaaaley/roleplay), a language for back ends, and works the same way. It writes no code for any framework. The glue to frameworks and components is in [wardrobe](https://github.com/whaaaley/wardrobe), so those tools can go on changing and only the glue follows.

**Nothing runs yet.** This is a new start. So far the words of the language are there, and a command that checks programs for mistakes. The engine comes next. Versions up to v0.8.0 were a compiler, and nobody works on them any more.

## Background

Most of a page's code connects one thing to the next: loading, errors, forms and dialogs.
That code is tied to one framework and one component library, so changing either means writing the app again.
Cosplay keeps the app in one place and the tools in another.

- [The language](docs/language.md), with an example
- [The contract](docs/contract.md): what a back end says about itself
- [Dictionary](docs/dictionary.md): every word
- [The layer](docs/layer.md): which tools can be swapped
- [The command](docs/command.md): how a program is checked
- [Structure](docs/structure.md): the modules, as in roleplay

## Install

You need Go 1.27 or newer:

```sh
git clone https://github.com/whaaaley/cosplay
cd cosplay
go build -o build/cosplay .
```

## Usage

A program is a folder with its `.cosplay` files and the [contracts](docs/contract.md) of its back end. Check the to-do app:

```sh
build/cosplay check docs/examples/todo
```

## Project structure

```
docs/      the language, and the examples
grammars/  the colors of the language, for editors and timbre
scripts/   the checks
src/       the reader and the checker, one module in each folder
main.go    the command
```

## Testing instructions

```sh
scripts/check lint  # the rules and the file names
scripts/check test  # the tests
scripts/check cov   # how much the tests reach
```

## Code style

- A word of the language is added to `src/words` and to `docs/dictionary.md` in the same commit. A test compares them.
- A new module gets the folder name roleplay has for it, where there is one.

## Contributing

Each commit is one Conventional Commits line. Run `git config core.hooksPath .hooks` once per clone to have it checked.

## License

[MIT](LICENSE)
