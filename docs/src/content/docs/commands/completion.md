---
title: completion
description: Generate shell completion scripts
---

Examples:
  aliases completion bash > /etc/bash_completion.d/aliases
  aliases completion zsh > ~/.zsh/completion/_aliases
  aliases completion fish > ~/.config/fish/completions/aliases.fish
  aliases completion powershell > aliases.ps1

## Usage

```bash
aliases completion [bash|zsh|fish|powershell]
```

## Source

See [completion.go](https://github.com/imdevan/aliases/blob/main/cmd/aliases/completion.go) for implementation details.
