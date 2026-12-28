# User interface

Not normative. [contracts/ui.md](../contracts/ui.md) says what must be true;
this says how, with a full token table and a neutral default theme.

**The rule in a paragraph.** One theme file defines the tokens; everything on
a page reads them. Every page sits in one frame, begins with a title and one
line of help, offers one main action, and has an answer for loading, empty and
failed. A company's look is a theme: other values under the same names.

**Why it is that way.** A shared component library would tie every product to
one framework and one release train, for a result a person mostly sees as
colour, spacing and words. Tokens and rules travel to any framework
([0017](../decisions/0017-ui-is-rules-and-tokens-not-a-library.md)).

**In the example.** The [url-shortener's web
front end](https://github.com/truvity/url-shortener/tree/master/web) applies
it with a component library: the theme file, a theme object built from the
tokens, and the tests that hold both.

## The tokens

The names are the contract (U2). The values below are a neutral default:
slate surfaces, one blue accent, the system's fonts, nothing to download. The
pairs meet U26 in both schemes. A product with one deliberate scheme keeps
one column (U4).

### Colour

| Token | Role | Light | Dark |
|---|---|---|---|
| `--ui-color-canvas` | the page behind everything | `#f7f7f8` | `#101012` |
| `--ui-color-surface` | cards, tables, the bar, the navigation | `#ffffff` | `#18181b` |
| `--ui-color-surface-raised` | menus, dialogs | `#ffffff` | `#202024` |
| `--ui-color-text` | body and headings | `#18181b` | `#f4f4f5` |
| `--ui-color-text-muted` | help, meta, secondary text | `#55555f` | `#ababb5` |
| `--ui-color-border` | decorative dividers | `#e4e4e7` | `#2e2e34` |
| `--ui-color-border-strong` | the edge that identifies a control | `#75757f` | `#75757f` |
| `--ui-color-accent` | main action, links, current place | `#2450b8` | `#93b2ff` |
| `--ui-color-on-accent` | text on the accent | `#ffffff` | `#0b1838` |
| `--ui-color-selected` | hovered or selected row and item | `#ececef` | `#2a2a30` |
| `--ui-color-focus` | the focus ring | `#2450b8` | `#93b2ff` |
| `--ui-color-danger` | error and destructive words | `#a8231c` | `#ffa299` |
| `--ui-color-danger-surface` | behind an error | `#fdecea` | `#3a1714` |
| `--ui-color-warning` | warning words and icons | `#7a4d00` | `#f2c062` |
| `--ui-color-warning-surface` | behind a warning | `#fff3d6` | `#33260a` |
| `--ui-color-success` | success words and icons | `#136339` | `#72d7a2` |
| `--ui-color-success-surface` | behind a success | `#e3f4ea` | `#0f2e1f` |
| `--ui-color-info` | information words and icons | `#1f4a99` | `#a3bfff` |
| `--ui-color-info-surface` | behind information | `#e8effc` | `#14223f` |

Status colours are text colours first: they are dark on light and light on
dark, so the same token works as words on a surface and on its own tint.

### Type, space, shape, motion, size

| Token | Default | A theme may change it |
|---|---|---|
| `--ui-font-sans` | `system-ui, -apple-system, "Segoe UI", Roboto, sans-serif` | yes |
| `--ui-font-display` | the value of `--ui-font-sans` | yes |
| `--ui-font-mono` | `ui-monospace, SFMono-Regular, Menlo, Consolas, monospace` | yes |
| `--ui-text-xs`, `-sm`, `-md`, `-lg`, `-xl`, `-2xl` | 0.75, 0.875, 1, 1.25, 1.5, 2 rem; body text is `sm` or `md`, a control on a narrow screen `md` | yes, none below 0.75rem |
| `--ui-space-1` … `--ui-space-7` | 4, 8, 12, 16, 24, 32, 48 px | no |
| `--ui-radius-sm`, `-md`, `-lg` | 6, 10, 16 px | yes |
| `--ui-shadow-raised` | `0 1px 2px rgb(0 0 0 / 0.06), 0 8px 24px -12px rgb(0 0 0 / 0.14)` | yes |
| `--ui-shadow-overlay` | `0 24px 60px -24px rgb(0 0 0 / 0.35)` | yes |
| `--ui-motion-fast`, `--ui-motion-base` | 120 ms, 200 ms; both 0 ms under reduced motion | no longer than 300 ms |
| `--ui-width-content`, `--ui-width-text`, `--ui-width-nav` | 72rem, 62ch (about 70 characters of running text), 16rem | no |
| `--ui-height-bar` | 56 px | no |
| `--ui-size-target` | 44 px | no |
| `--ui-size-focus` | 2 px | no |

## The theme file

One file, served from the application's own origin, and the only place a
literal colour appears (U1).

```css
:root {
  color-scheme: light dark;
  --ui-color-canvas: #f7f7f8;
  --ui-color-accent: #2450b8;
  /* every other token of the table */
}

@media (prefers-color-scheme: dark) {
  :root {
    --ui-color-canvas: #101012;
    --ui-color-accent: #93b2ff;
  }
}

@media (prefers-reduced-motion: reduce) {
  :root {
    --ui-motion-fast: 0ms;
    --ui-motion-base: 0ms;
  }
}

@media (max-width: 599px) {
  input,
  select,
  textarea {
    font-size: var(--ui-text-md);
  }
}

:focus-visible {
  outline: var(--ui-size-focus) solid var(--ui-color-focus);
  outline-offset: 2px;
}
```

A company's theme is a second file with the same names, loaded after this one
or built in its place. It lives with the company's configuration, not in the
product's public repository.

With a component library that has its own theme object, point the object at
the tokens and do not repeat the values. A library that computes hover and
tint colours from a literal cannot take `var(…)`: give it its own
CSS-variable mode, or override the few places where it computes.

## The frame and a page

```html
<a class="skip" href="#content">Skip to content</a>
<header><!-- product name · search · signed in as · sign out --></header>
<nav aria-label="Main"><!-- named groups, the current item aria-current="page" --></nav>
<main id="content" tabindex="-1">
  <header>
    <h1>Invoices</h1>
    <p>What you have billed, newest first.</p>
    <!-- at most one main action -->
  </header>
  <!-- what waits for the reader · what they came to do · reference -->
</main>
```

## The states of a view

| State | Says | Offers |
|---|---|---|
| loading | what is loading | nothing; `role="status"` |
| empty | what would be here | how to make the first one |
| nothing matches | that the filter hid everything | clearing the filter |
| failed | what did not happen, in plain words | try again |
| not allowed | that this account may not | who can grant it |
| no answer | that the server could not be reached | reload, or sign in again |

## Words and formats

"Save changes", not "Submit". "Could not load the list", not "Error 502";
a code may follow the sentence for whoever is asked for help. Sign-in buttons
name the account: "Sign in with your work account". A date is `3 Mar 2027`,
from `Intl.DateTimeFormat(undefined, { dateStyle: "medium" })`, never
`03/04`.

## Traps

- **Grey on grey.** The muted colour is checked on the canvas and forgotten on
  the hovered row. The contrast test lists every surface.
- **A border that is the only edge of an input** needs 3:1; a hairline that
  only separates rows does not. They are two tokens.
- **A tinted badge** (colour at 10 to 15 per cent behind the same colour as
  text) usually fails 4.5:1. Check the composed pair, not the two tokens.
- **A dark scheme that keeps a light scheme's "on" colour.** Dark text on a
  dark tint reads as an empty badge.
- **Run-time styling and the policy.** A library that inserts `<style>`
  elements needs a nonce (U34); a report-only policy hides this until the day
  it is enforced.
- **The request that never fails in development.** Empty, failed and
  not-allowed are drawn in a test, not discovered.
