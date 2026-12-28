# 0017 — A user interface is held by rules and tokens, not a shared component library

**Status:** accepted

## Context

The contracts bound what a service does at its process boundary and said, of
a front end, that "the rest is design". Each application then chose its own
frame, colours, empty states and words, and a person who used two of them
learned both.

The obvious remedy is a shared component library. It has a cost that does not
show on the first day: every product takes one framework at one major
version, upgrades together or forks, and waits for the library to grow the
component it needs. Applications that already stand on a different library
would be rewritten to get a look they could have had from twenty colour
values. And most of what makes two applications feel alike is not a button's
implementation: it is where things are, how many of them there are, what an
empty list says.

## Decision

A [UI contract](../contracts/ui.md), written in design tokens (CSS custom
properties), layout and behaviour, naming no component library. A product
keeps the library it has and feeds its theme from the tokens. A company's
look is a theme: other values under the same names, kept with the company.

The contract binds a repository that adopts it, and no other. How an
application looks is a product decision with an owner, and a shared engineering
repository is not that owner.

### Roads not taken

- **A shared component library.** For the reasons above. It may still arrive
  inside one family of products on one framework; it would sit under this
  contract, not replace it.
- **A CSS framework as the standard.** It standardizes how styles are written,
  which a user never sees, and leaves what they do see open.
- **A design-tool file as the source of truth.** It cannot be tested, and
  what cannot be read by the build drifts from what ships.
- **Guidelines without rules.** A page of taste is agreed with and not
  followed. A rule with a number can be tested.
- **Binding every web page by default.** It would make this repository decide
  design for products whose design is decided elsewhere.

## Consequences

### Good

- A product adopts it without changing framework.
- Contrast, the states of a view and the policy headers become tests.
- A rebrand is one file.

### Bad

- **Alike is not identical.** Two products built with two libraries will differ
  in their controls, and nothing here stops it.
- **Much of it is checked by review.** The conformance table says which rules;
  they will be broken without anybody noticing.
- **Each product writes its own tests** for contrast and states; a change to a
  token's name is a change in every adopter.
- **The default theme is nobody's taste.** A product that wants a character of
  its own has to write a theme.

### Neutral

- Fonts and icons are not fixed: the default is the system's font, and a
  theme that ships fonts serves them itself.
