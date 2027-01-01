---
name: subtract-first
description: Remove dead paths, stale docs, and unused UI state before adding a replacement.
---

# Subtract before you add

Use this when a rewrite, bug fix, or feature would otherwise stack a new path on an old one.

1. List the current path that the change replaces.
2. Delete the dead handler, flag, doc sentence, or UI state.
3. Then add the smallest replacement that meets the done check.
4. Update every English and Traditional Chinese doc that named the old path.

Do not keep a public read route, a stale CSP exception, or an outdated README table after the replacement lands.
