---
name: model-boundary
description: Model scene, token, and error types first, then validate only at process boundaries.
---

# Model the boundary

Use this when adding stateful logic, HTTP handlers, compute input, or UI state.

## Domain

- `Scene` is resolution, frequency, phase, point count, value range, and points.
- A token is present or absent. Empty expected tokens fail closed.
- An API error is a code, a message, and a request id.

Encode those shapes in types. Do not scatter the same range checks across handlers without a shared validator.

## Boundary

Validate here:

- environment config at process start
- HTTP JSON size, unknown fields, and numeric bounds
- compute token and API bearer token
- scene payload returned by Rust before it is stored

After a value is parsed into the domain type, internal code may trust it.

## Illegal states

- Resolution outside 4..24 must not reach the sampler.
- A stored scene must match `resolution^3` points.
- Public bind addresses must not start the API or compute process.
