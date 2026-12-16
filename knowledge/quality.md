# Release checklist
- [ ] Requirements and platform/version pinned.
- [ ] Source review, dependency review, asset license review.
- [ ] No secrets, hidden data collection, insecure endpoints or untrusted executable downloads.
- [ ] Exact hook signatures from target bindings.
- [ ] Test lifecycle: launch, pause, resume, reset, exit, reload, repeated interactions and conflicts.
- [ ] Test classic/platformer/dual only where supported; disable unsupported features explicitly.
- [ ] Validate malformed data, timeouts, repeated events, bounded queues.
- [ ] Accessibility, performance, memory cleanup, no main-thread blocking.
- [ ] Standalone tests and successful compile.
- [ ] Inspect package, hash, verify metadata.
- [ ] Runtime smoke test on actual supported game or clearly mark not tested.
- [ ] Explicit user approval before distributing proprietary source or installing native code.

A hash establishes integrity relative to a trusted registry, not safety. A successful build does not guarantee compatibility, security or absence of crashes. Use a separate test installation and keep backups. Never advise disabling security controls.
