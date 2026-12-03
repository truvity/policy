# 0016 — A component names its process and the steps before it, in the library

**Status:** accepted

Amends [0009](0009-charts-pass-config-through-and-share-a-library.md): what the
library renders for a component.

## Context

[0009](0009-charts-pass-config-through-and-share-a-library.md) gave every
service chart the same Deployment from `service-lib`, and said that a chart
needing a different one "has to say what the library lacks, in the library".
Two things a real service needed were missing.

**One image, several processes.** Many programs ship one image that runs as a
web server, as background workers and as a scheduler, chosen by the command.
The library ran the image's entry point and nothing else, so such a program
could not use it without one image per process: a build of the same bytes
several times over, to pick an entry point. The twelve factors already name
the shape: an admin process is the same image with a different entry point,
and so is any other process of the same program.

**Work in the pod before the process.** Some processes read files that are
produced from the release and cannot sit in the image as built, such as assets
generated into a writable directory when the root file system is read-only.
The library rendered no init container, and a chart that wrote its own
Deployment to add one would have left the library.

## Decision

**`platform.command`** is the process a component runs, as a list of
strings, when the image's entry point is not it. It replaces the entry point.
The file still reaches the process as `platform.config` says, in the variable
`pathEnv` or as the `pathFlag` argument after the command. Absent, the image's
entry point runs, as before.

**`platform.prepare`** is a list of steps, `{name, command}`, rendered as init
containers, in order. Each runs with the component's image, file, environment,
secrets, mounts, resources and security context, and with no argument, so that
a step sees exactly what the process will. A step's name must be unique in the
pod and never the component's own; the library refuses a collision at render.

Neither changes the render of a chart that does not set it: the bytes are the
same.

## Consequences

### Good

- A program of several processes uses the library once per process, from one
  image, each process with its own probes, rollout and account.
- A step sees the process's file, secrets and mounts by construction; a chart
  cannot give a step a different environment by accident.
- A chart that needs either no longer writes its own Deployment.

### Bad

- **A command is a second place a process is named.** The image's entry point
  stops being the one answer to "what runs". A chart that sets `command` for a
  single-process image hides what the image says; the guide asks for it only
  when one image runs several processes.
- **A step is a place to put work that belongs elsewhere.** Waiting for a
  dependency in a step turns an outage of that dependency into pods that never
  start; checking identity in a step can only report forever, because a restart
  never goes back through admission
  ([0013](0013-pods-are-admitted-with-their-identity.md)). The schema and the
  guide say so; nothing can check intent.
- **Steps run with the process's resources**, so a step that needs more than
  the process cannot have it. Splitting the two would be a second resources
  block per step for a case nobody has needed yet.

### Neutral

- The conformance helpers already read init containers (`EnvIsDeclared`,
  `SecretsAreFiles`), so a step is held to the same environment and secret
  rules as the process.
- Work that can happen when the image is built belongs in the build. A step is
  for what cannot.
