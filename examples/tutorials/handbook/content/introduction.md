# Kettle

Kettle runs the tasks of a project: building, testing, tidying. You write
each task once, in a `kettle.toml` at the root of the project, and anyone
who clones it runs the same commands the same way.

```sh
kettle test
```

## Why Kettle

- **One file.** Every task lives in `kettle.toml`, next to the code.
- **Tasks that wait for each other.** A task names the tasks it needs, and
  Kettle runs those first, once each.
- **Nothing to install on the build server** but Kettle itself: a single
  program with no dependencies.

Start with [installing Kettle](/install/), then [configure](/configuration/)
your first tasks.
