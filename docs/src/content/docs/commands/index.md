---
title: index
description: Refresh the SQLite alias index
---

Scan alias files and update the SQLite index for search and fast querying.

## Usage

```bash
aliases index
```

## Flags




| Flag | Type | Description |
|------|------|-------------|
| --bg | bool | run indexer silently in background mode |
| -c, --config | string | config file path |


## Source

See [index_cmd.go](https://github.com/imdevan/aliases/blob/main/cmd/aliases/index_cmd.go) for implementation details.
