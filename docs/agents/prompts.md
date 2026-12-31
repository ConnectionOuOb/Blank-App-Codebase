# Agent prompt templates

Use these as starting prompts. Fill the brackets. Keep the done check.

## Feature

```text
Goal: [what should be true]
Done when: [command or observation that can pass or fail]
Show: [HTTP body, test output, or stored scene.json]
Known: [route, file, or error]
Constraint: keep Go as the API boundary, Rust as compute, Next.js + three.js as the UI.
```

## Bug

```text
Goal: [symptom]
Repro first. Do not change code until the failure is observed.
Done when: the same repro now passes.
Show: before and after output.
```

## Docs

```text
Goal: update README.md and README.zh-TW.md for [change]
Done when: both files name the same commands, ports, and env vars.
Constraint: Traditional Chinese only in the zh-TW file. No LICENSE invention.
```

## Review

```text
Read the diff. Do not change code yet.
Report only bugs, security issues, or contract breaks, each with a file path and a repro.
```
