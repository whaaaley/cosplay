# The layer

A program says what is on a screen. The layer says which tools put it there, one line for each job. These lines stand together in `app.cosplay`, one file of each program:

```cosplay
use vue for framework
use viewport for components
use tanstack for load, act
use trpc for calls
```

**To swap a tool, change its line.** The screens stay as they are. The glue for each tool is in [wardrobe](https://github.com/whaaaley/wardrobe).

A component set has to exist for the framework. Our own, `viewport`, exists for Vue alone, so going from it to React changes two lines, the framework and the components. Wardrobe names the sets that fit. `cosplay check` looks only whether each job has one tool, so a new tool needs no change in cosplay.

Each job has to work with at least two tools from different projects, better three, and all of them pass the same tests.
That is what shows whether a word describes the job or one tool.

## Names of the layer

These names say what something does, and none is a library's. So a swap never changes them.

| Behind | Names |
| --- | --- |
| `layout` | `workspace` with the slots `main` and `aside` and the menu. `docs` with `main` and `aside`. `site` and `plain` with `main` |
| `as`, at a value | `relativeTime` for a time, `link` and `copyField` for a text |
| `as`, at a field | `textArea` for a text |
| `as`, at a list | `bubbles` |
| `accent` | `blue`, `green`, `orange`, `red`, `violet` |
| `corners` | `round`, `square` |
| `spacing` | `compact`, `wide` |
| `ready` | `signIn`, `signUp` |

A program with a `ready` also needs a tool for it, as in `use betterAuth for ready`.

## The candidates

Downloads are those of one week on npm, looked up on December 31, 2026.

| Job | First | Second | Third |
| --- | --- | --- | --- |
| Framework | Vue, 24 million | React, 280 million | Svelte, 10 million |
| Components | Our own, for Vue | shadcn, 18 million | Bootstrap, 5.6 million |
| Loading | TanStack Query, 90 million for React | SWR, 22 million, for React | open |
| Calls | tRPC, 6.5 million | JSON over HTTP | Worker RPC, for pages made on the server |
| Streams | Server-sent events | WebSocket | open |

None of them is plugged in yet. The first are Vue with our own components, and React with shadcn.

## Why these components

- **Shadcn** has versions for React, Vue and Svelte with largely the same components. The framework can change and the look can stay.
- **Bootstrap** is classes and no framework code, so it works under all three. Dialogs are the browser's own.
- **Our own** exist for Vue alone. With React or Svelte a program takes shadcn or Bootstrap.

Our own are private, so whoever has no right to read them takes one of the other two.

## Looked at and left for later

| Library | For | Downloads | Why later |
| --- | --- | --- | --- |
| daisyUI | any | 1.9 million | Comes next. It is classes for Tailwind, and needs nothing of a framework |
| MUI | React | 10.8 million | Made for one framework |
| Ant Design | React | 4.8 million | Made for one framework |
| Nuxt UI | Vue | 1.2 million | Made for one framework |
| Vuetify | Vue | 1.2 million | Made for one framework |
| PrimeVue | Vue | 0.8 million | Made for one framework, and no longer under the MIT license |
| Ark UI | React, Vue, Svelte, Solid | 1.2 million for React | Has no styles of its own |
