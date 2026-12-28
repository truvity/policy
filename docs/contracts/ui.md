# The UI contract

Version: 1.0 · Effective: 2026-12-28 · Changes: see [CHANGELOG](../../CHANGELOG.md)

**Normative for a repository that adopts it.** What a web application's pages
do, so that someone who has used one can use the next without being taught.
It names no component library: it is written in design tokens (CSS custom
properties), layout and behaviour, and a product built with any library can
satisfy it.

The failure this prevents: every application invents its own frame, its own
colours and its own idea of what an empty list looks like, and the second one
is learned from scratch. The last states to be designed, the error and the
empty one, are the ones a person meets on the worst day.

## Scope

This contract binds a repository that **adopts** it, by saying so in its
`README.md` with the version it was read at. Nothing makes it apply by
itself: no other contract requires it, and no shared check or lint turns it
on. A product with its own design owner is out of scope unless that owner
adopts it.

In an adopting repository it binds the pages a person uses to do something.
It does not bind generated API reference pages, third-party consoles, or
publications whose layout is their content.

Each rule says what must be true, why where that is not obvious, and how it
is checked. **MUST** is the rule; **SHOULD** is the rule unless the product
writes down why not. [guides/ui.md](../guides/ui.md) shows how, and holds the
full token table and a neutral default theme.

## 1. Tokens and theme

- **U1.** Every colour, font family, type size, radius, shadow and duration on
  a page **MUST** come from a token defined in one theme file, so that a look
  is changed in one place. *Checked by:* a test that finds no colour literal
  outside the theme file.
- **U2.** The theme **MUST** define every token the
  [guide's table](../guides/ui.md#the-tokens) names, under that name, so that
  one theme fits every product. *Checked by:* a test over the theme file.
- **U3.** A theme **MAY** change colours, fonts, radius, shadow, logo and
  pictures, and **MUST NOT** change the spacing steps, the smallest text size,
  the target size, the focus ring width, the longest duration, the height of
  the top bar or the content and navigation widths: those are what makes a
  page usable, not what makes it someone's.
  *Checked by:* a test that asserts the fixed values.
- **U4.** A page **SHOULD** have a light and a dark scheme and follow the
  system's preference; every scheme it has meets U26, and a switch **MAY** be
  offered, and is then remembered. *Checked by:* the contrast test of U26 runs
  over every scheme.

## 2. Frame and composition

- **U5.** Every page **MUST** sit in one frame: a top bar (the product's name,
  and who is signed in with a way out when the application knows), one `main`
  landmark, and, past five destinations, a side navigation. *Checked by:* a
  render test of the frame.
- **U6.** A page **MUST** have one purpose and one `h1` that names it.
  *Checked by:* a render test that counts one `h1`.
- **U7.** A page **MUST** begin with a header: the title, one line saying what
  the page is for, and at most one main action. *Checked by:* one shared
  header component; review.
- **U8.** Blocks **SHOULD** be ordered by what the reader needs first: what
  waits for them, then what they came to do, then what they may look up.
  *Checked by:* review.
- **U9.** A home page **SHOULD** answer "what do I do now": what needs the
  person, then where they left off, then ways in, with at most one featured
  item and six blocks. A block with nothing to say is absent. *Checked by:*
  review.
- **U10.** Content width **MUST** be capped, and running text held to about
  65–75 characters a line. *Checked by:* review at 1440 px (U33).

## 3. Navigation

- **U11.** The current place **MUST** be shown: the navigation marks it with
  `aria-current="page"`, and both the `h1` and the document title name it.
  *Checked by:* a render test.
- **U12.** Side navigation **MUST** hold its destinations in named groups and
  leave out what this person may not open. It **SHOULD** have at most five
  groups of at most seven: more than that is a product that needs a hub page,
  not a longer list. *Checked by:* a test over the navigation's data; review
  for the rights.
- **U13.** A product with more destinations or records than fit a glance
  **SHOULD** offer search from every page, opened by a visible control and by
  `Ctrl`+`K` / `⌘`+`K`. *Checked by:* a test of the shortcut.
- **U14.** Every view **MUST** have its own address, the browser's back
  **MUST** work, and a page under another **MUST** link back to its parent by
  name. *Checked by:* review.
- **U15.** On a narrow screen the side navigation **MUST** become a drawer
  behind a labelled button; a bottom bar **MAY** repeat at most five of the
  most used destinations. *Checked by:* review at 390 px.

## 4. Visual language

- **U16.** There **MUST** be one accent colour, used for the main action,
  links, the current place and focus. Status colours **MUST** mean status and
  nothing else. *Checked by:* review.
- **U17.** Depth **SHOULD** be told by three surfaces (canvas, surface,
  raised), with shadow only for what floats. Translucency **MAY** be used
  only where text contrast holds over anything that can scroll under it.
  *Checked by:* review.
- **U18.** Text **MUST** use the type scale and be at least 0.75 rem; body text
  **SHOULD** be at least 0.875 rem, and a form control's text 1 rem on narrow
  screens, which stops phones zooming on focus. Spacing **MUST** use the
  spacing steps. *Checked by:* a test that no smaller size is defined; review.
- **U19.** Motion **MUST** last at most 300 ms, **MUST NOT** be the only thing
  that says something happened, and **MUST** stop when the system asks for
  reduced motion. *Checked by:* a test that the theme zeroes the durations.
- **U20.** A picture **MUST NOT** carry text that matters, **MUST** have a text
  alternative (empty when decorative) and **MUST** hold its space before it
  loads. Icons **SHOULD** come from one set; an emoji is not an icon or a
  logo. *Checked by:* review.

## 5. Components

- **U21.** A view **MUST** show at most one filled button, its main action.
  A button's words say what it does ("Save changes", not "OK" or "Submit").
  *Checked by:* review.
- **U22.** An action that destroys or cannot be undone **MUST** ask first,
  naming the thing and the effect, or offer an undo. *Checked by:* a test of
  the action.
- **U23.** Records with the same fields **MUST** be a table with column
  headers, or a list on a narrow screen; numbers align right, and the page
  itself never scrolls sideways for them. A long list **MUST** say whether
  there is more and offer a filter, search or paging. *Checked by:* a render
  test; review at 390 px.
- **U24.** Every form control **MUST** have a visible label (a placeholder is
  not one). An error **MUST** appear by what it concerns, say what to do, and
  leave what was typed. A button **MUST** say when it is working. *Checked
  by:* a render test for the labels; a test per form for the rest.
- **U25.** A status **MUST** be told in words, not by colour alone. A dialog
  **MUST** keep focus inside, close on `Escape`, return focus, and scroll
  within the screen. *Checked by:* review.

## 6. Access

- **U26.** Pages **MUST** meet [WCAG 2.2](https://www.w3.org/TR/WCAG22/) level
  AA. In every scheme the product has: text 4.5:1 against its background (3:1 when large);
  focus indicators, and the edges or marks that identify a control, 3:1.
  *Checked by:* a contrast test over the theme's token pairs.
- **U27.** Everything **MUST** work by keyboard, in reading order, with a
  visible focus ring of at least 2 px, and a first link that skips to the
  content. *Checked by:* a test for the skip link; review.
- **U28.** A pointer target **MUST** be at least 24 × 24 px and **SHOULD** be
  44 × 44 px on a touch screen. The document **MUST** declare its language,
  and a result that arrives later **MUST** be announced (`role="status"` or
  `role="alert"`). *Checked by:* a render test for the language and the
  roles; review for size.

## 7. States and words

- **U29.** Every view that asks for data **MUST** show: loading; empty, saying
  what would fill it and what to do; failed, with a way to try again; not
  allowed; and no answer (offline or signed out). A change that succeeded
  **MUST** be confirmed where the person is looking. Loading, empty and failed
  **MUST NOT** look alike. *Checked by:* a render test per state.
- **U30.** Sample, demo or illustrative data **MUST** be marked as such on
  every page that shows it, so that nobody acts on it. *Checked by:* review.
- **U31.** Words **MUST** be plain and short, headings and labels in sentence
  case. A person **MUST NOT** be shown an internal code, identifier or stack
  trace as the message. A sign-in control **MUST** say whose account is meant.
  *Checked by:* review.
- **U32.** Dates and numbers **MUST** be formatted for the reader's locale,
  with the month as a word wherever day and month could be swapped. *Checked
  by:* a test of the formatter.

## 8. Screens and technical limits

- **U33.** Pages **MUST** work at 390 px and at 1440 px, and reflow at 320 px
  without the page scrolling sideways, except for what needs two dimensions to
  be understood, such as a data table, a block of code or a map
  ([WCAG 1.4.10](https://www.w3.org/TR/WCAG22/#reflow)): that scrolls inside
  its own box, and on a narrow screen a list is still preferred (U23). A page
  that people keep on paper
  **SHOULD** print without its navigation. *Checked by:* screenshots at both
  widths with the change that alters a page.
- **U34.** Pages **MUST** work under a Content-Security-Policy whose
  `script-src` has neither `'unsafe-inline'` nor `'unsafe-eval'`, and served
  markup **MUST NOT** carry `style` attributes. `style-src` **SHOULD** need no
  `'unsafe-inline'` either: a library that creates style elements at run time
  is given a nonce. *Checked by:* a test of the header the server sends.
- **U35.** A page **MUST** load nothing from a third party: fonts, pictures,
  scripts and styles come from its own origin, so that a reader is not
  reported to anyone and the policy stays short. *Checked by:* `default-src
  'self'` in the header test.
- **U36.** The first view **SHOULD** transfer at most 500 kB compressed, with
  at most two downloaded font families. *Checked by:* the build's size report, read at
  review.

## Conformance

| Rules | Mechanism |
|---|---|
| U1–U3, U18, U19 | a test over the product's theme file |
| U4, U26 | a contrast test over the theme's token pairs, every scheme it has |
| U5–U7, U11, U23, U24, U28, U29, U32 | the product's render and unit tests |
| U12, U13 | a test of the navigation data and the shortcut, where the product has them |
| U34, U35 | a test of the response headers |
| U8–U10, U14–U17, U20, U21, U25, U27 (order), U30, U31 | review — unchecked |
| U15, U33 | screenshots at 390 px and 1440 px — unchecked by CI |
| U36 | the build's size report — unchecked by CI |

This repository ships no shared UI check. A product's tests are its own, and a
green `just check` here says nothing about a product's pages.
