---
name: repo-work
description: Work on Blank-App-Codebase with a stated goal, a pass/fail done check, and proof from the real stack.
---

# Repo work

Use this when changing Blank-App-Codebase.

## Prompt shape

State five things, each in one sentence:

1. Goal. What should be true after the change.
2. Done check. A command or observation that can pass or fail.
3. Proof. The real output, stored scene, screenshot, or HTTP body you want to see.
4. Known facts. Logs, routes, or files that save a search.
5. Constraints. Examples: do not change the API contract, Traditional Chinese only, no new dependency.

Leave out the how unless a constraint requires it.

## Work rules

- Name the data shape before writing logic. Scene points, tokens, and error codes are the core types.
- Subtract dead paths before adding a new one.
- Change the smallest surface that meets the done check.
- Validate at process boundaries: HTTP JSON, env config, compute input. Trust typed values after that.
- Keep Go as the network boundary, Rust as CPU compute, Next.js as the UI, three.js as the 3D view.
- `GET /v1/scene` and `POST /v1/compute` require the bearer token.
- Do not commit secrets, `.env`, or tokens.
- Docs stay English plus Traditional Chinese. Do not add Simplified Chinese.
- Do not invent a LICENSE.

## Done

A change is done only after the matching check in `.agents/skills/verify-stack/SKILL.md` has been run and the output is reported.
