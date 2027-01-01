# Commands

## kettle *task*

Runs the task, after the tasks it needs.

```sh
kettle test
```

## kettle list

Lists the tasks in `kettle.toml`, each with the tasks it needs.

## kettle version

Prints Kettle's version.

> Kettle looks for `kettle.toml` in the current folder and then in each
> folder above it, so the commands work anywhere in the project.
