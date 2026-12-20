---
title: aliases
description: alias manager
---

alias manager

## Usage

```bash
aliases
```

## Flags




| Flag | Type | Description |
|------|------|-------------|
| -a, --add | bool | interactive add alias form |
| -c, --config | string | config file path |
| -i, --interactive | bool | interactive alias browser |
| -v, --version | bool | print version information |
| -y, --yes | bool | skip confirmation, and interactive prompts |


## Available Commands


- [`add`](/commands/add) - Add a new alias
- [`completion`](/commands/completion) - Generate shell completion scripts
- [`config`](/commands/config) - View or edit configuration
- [`config-init`](/commands/config-init) - Generate a default config file
- [`delete`](/commands/delete) - Delete an alias
- [`edit`](/commands/edit) - Edit an alias or open aliases file in editor
- [`import`](/commands/import) - Import aliases from a file or folder
- [`index`](/commands/index) - Refresh the SQLite alias index
- [`list`](/commands/list) - List all aliases
- [`search`](/commands/search) - Search aliases in the index

## Source

See [root.go](https://github.com/imdevan/aliases/blob/main/cmd/aliases/root.go) for implementation details.
