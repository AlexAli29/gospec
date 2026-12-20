# Critical branch review

Linux amd64 with Go 1.27.4, race instrumentation and shuffled tests. Source digest `b486fe88c979fce62e6c7971fb79c3ddd874099ab57e69df5c0cd65ddfd90acc`. See [all packages](coverage.json) and [all functions](coverage.txt). Package totals include every profiled statement. Rows below group the critical decisions by function. Each basic block contributes the number of statements in the Go coverage profile once, regardless of execution count.

|Group|Functions|Statements hit|Coverage|
|---|---|---:|---:|
|JSON field selection|validTag, fields, deref, parseFieldTag|87/88|98.86%|
|Component names and identities|identityRules, typeKey, sanitize, suffix, short, prepare|114/115|99.13%|
|Presence and nullability|structure, fieldNull, canNull, nullable, checkLiteral, apply|110/111|99.10%|
|Local references|pointer, localRef|28/29|96.55%|
|All library functions|root package|3142/3421|91.84%|

## Missed branches

- [fields.go](../fields.go#L95) returns through the older JSON tag parser on the other build configuration.
- [identity.go](../identity.go#L65) uses source position for a function-local type when no enclosing function declaration is available.
- [schema.go](../schema.go#L190) exits literal null analysis for non-struct types.
- [document.go](../document.go#L154) rejects an invalid percent escape. An independent invocation of the built Linux CLI rejected `#/components/schemas/%xx` with exit 1. That check is outside the Go profile.

The full profile includes lower-coverage dispatch, parameter coercion, validation, XML, and middleware paths. The percentages above do not measure SDK behavior or platform coverage. Recreate the Go profile with `make analyze`. The raw file is .work/core.cov. Use `go tool cover -html=.work/core.cov` for line-level inspection.
