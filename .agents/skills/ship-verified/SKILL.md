---
name: ship-verified
description: Land Blank-App-Codebase only after an independent check of the current head, then push dev and main once each.
---

# Ship verified

Green CI is an input, not a verdict.

## Before land

1. Run `.agents/skills/verify-stack/SKILL.md` on the candidate head.
2. Have a check that did not author the change confirm the user-visible path.
3. Confirm the verdict still names the current commit. A new push needs a new verdict.

## Branch path

1. Commit on a patch branch.
2. Merge the patch branch into `dev`.
3. Delete the patch branch.
4. Merge `dev` into `main`.
5. Push `dev` once and `main` once.
6. Wait for CI on both branches. Report the run URLs and conclusions.

Do not force-push `main`. Do not skip hooks. Do not edit git config.
