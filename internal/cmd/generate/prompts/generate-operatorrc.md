This project is missing an `operatorrc.yaml` config file. It tells the `operator review` command which commands to run for formatting and for linting/checking.

Create a new file named exactly `operatorrc.yaml` in the current working directory. Only the current working directory — do not look at, read from, or write to any parent directory or the repository root.

Inspect this project (Makefile, package.json, build scripts, etc.) to determine the correct commands for formatting and for linting/checking, then fill in the schema below with those commands. Each of "format" and "check" is a list of commands, run in order; "check" stops at the first command that fails. Each command is itself an argv list: the program name followed by its arguments, one entry per item, no shell parsing.

Schema example:

{{SAMPLE_YAML}}

Replace the example values with the actual commands for this project. Only create the file — do not run the commands, do not commit, and make no other changes.
