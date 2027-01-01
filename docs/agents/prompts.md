# Agent prompt templates

Fill the brackets. Keep the done check. Ask for proof from the real artifact.

## Feature

```text
Goal: [what should be true for the user]
Done when: [command or observation that can pass or fail]
Proof: [HTTP body, test output, screenshot, or stored scene.json]
Known: [route, file, or error]
Constraint: keep Go as the API boundary, Rust as compute, Next.js + three.js as the UI.
Subtract first: delete dead paths before adding a new one.
```

## Bug

```text
Goal: [symptom]
Repro first on the same surface the user sees. Do not change code until the failure is observed.
Root cause: name the first place the system went wrong.
Done when: the same repro now passes.
Proof: before and after output from that surface.
```

## Domain

```text
Name the data shape before writing logic.
Scene, token, and error code are the core types.
Validate at process boundaries. Trust typed values after that.
Illegal states should be unrepresentable.
```

## Verify

```text
Compile success is not proof.
Run cargo test --locked, go test -race ./..., npm run typecheck && npm run build, bash scripts/smoke.sh.
For UI work, open the production page, confirm the three.js canvas draws, and confirm the console has zero errors.
If a check could not run, report inconclusive and why.
```

## Ship

```text
A green CI run is not a verdict.
An independent check must run the change the way a user would.
Land only after that verdict matches the current head.
Patch branch, then dev, then main. Push each of dev and main once.
```

## Docs

```text
Goal: update every affected English doc and its Traditional Chinese pair for [change]
Done when: both files name the same commands, ports, env vars, and auth rules.
Constraint: Traditional Chinese only in zh-TW files. No Simplified Chinese. No LICENSE invention.
Lead with what the reader can do. One idea per sentence.
```

## Review

```text
Read the diff. Do not change code yet.
Report only bugs, security issues, or contract breaks, each with a file path and a repro.
Dismiss noise with a concrete reason.
```
