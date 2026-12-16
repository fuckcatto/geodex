# Build, verify and deliver
Geodex is Windows-first in this initial version. Other targets require a separate verified compiler configuration. Prefer official Geode tooling and a pinned SDK. The Docker image ghcr.io/geode-sdk/geode:windows-6.0.0 previously compiled a GD 2.2091 project; this is a known starting point, not a universal SDK selection.

1. Run standalone tests and inspect mod.json and resources. Ensure version and ID are correct. Review dependencies and code. Keep credentials and private source out of public builds.
2. Resolve existing IDs or exact reviewed source fingerprints first. New projects use authorized Cloudflare source publication, not the central repository. The following GitHub release flow is for legacy reviewed releases. Commit authorized legacy source to a separate user-owned repository. Use the provided Actions workflow if available; otherwise follow https://github.com/geode-sdk/build-geode-mod and official CI documentation. Build on push or manually with a validated project ID.
3. Read build logs for exact compiler diagnostics. Fix signatures from generated headers, then rebuild. Do not change SDK versions blindly. Report actual failures. Never say a build is complete when only CMake configured.
4. Verify artifact is a nonempty ZIP-format .geode containing mod.json and the expected Windows DLL. Verify matching mod ID/version/SDK/GD. Compute SHA-256.
5. Publish only after authorized review, as a GitHub Release asset named <mod-id>.geode; use tag project-<id>-v<version-without-v>. Register the exact release asset URL, SHA-256, commit, platform, and metadata in registry/projects/<id>.json. The registry may only contain real successful builds. Runtime-test status remains separate. Record log URL from the actual Actions run.
6. Return the install command only after the registry record is available on main. No automatic promotion from untrusted PRs, no third-party binaries without review, no secrets in public CI. Public GitHub Actions usage is subject to GitHub's terms and runner limits.

Examples and references:
- https://github.com/geode-sdk/build-geode-mod
- https://github.com/geode-sdk/docs/blob/main/getting-started/create-mod.md
- https://docs.github.com/actions
