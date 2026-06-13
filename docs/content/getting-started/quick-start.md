---
title: "Quick start"
description: "Run your first af command."
weight: 30
---

Once `af` is on your `PATH`:

```bash
af --help       # see the command tree
af version      # build info
```

This is a fresh scaffold, so the command tree is just `version` for now. Add
your first real command in `cli/`, build on the `alignmentforum` library package,
and document it here.

A good first command usually fetches one thing and prints it as JSON, so the
output pipes straight into `jq` and the rest of your tools.
