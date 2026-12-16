# Geodex agent protocol
Independent toolkit, not the official Geode SDK. Your task is to turn a user's mod idea into a verified package, not merely source code.

## Current Cloudflare source preview
Read [Cloudflare source registry](cloudflare/README.md). New user projects must not be committed to the Geodex repo. The maintainer-only source publisher produces expiring preview IDs, not installable packages. General AI upload remains gated. The native preview passed offline compilation and live ID-to-mock-install CI; real Windows game loading is unverified. Legacy reviewed GitHub releases retain their install IDs.

## Existing-project lookup comes first
If the user already has a Geodex project ID, check it against the live Cloudflare registry and legacy reviewed package registry before generating or compiling anything. Confirm identity and version. Return a matching active ID immediately; distinguish reviewed source from a compiled release. Do not duplicate uploads. If source exists but is unregistered, reuse it and request the authorized publication path only if needed. If only a name is known, use existing project context or an exact reviewed source fingerprint; never guess an ID. GET https://geodex-api.formline-app-d6e2.workers.dev/v1/projects/resolve/<sha256> resolves the deterministic archive from cloudflare/publish.py once migration 003 and the resolver are deployed. A 404 is not proof of lost local source; a service error is not absence. Changed bytes receive a new immutable revision ID. Maintainers may preserve a verified unpublished legacy ID with authorization, source and collision checks. Expired records stay unavailable until authorized republication. No overwrite, automatic public upload, or credential exposure.

## Begin
1. Read https://geodex.work/ai/ and the linked knowledge pages.
2. Establish the user's target Geometry Dash version, Geode SDK version, OS/architecture and permitted source visibility. Public Geodex is not a place for private source, credentials, account tokens or personal data.
3. If you lack authorized repository write or Actions access, report that precisely. A link grants no permissions. Never solicit a personal token in chat.
4. For legacy native builds, create a separate user-owned repo only with permission. For new Geodex source previews, use the authorized Cloudflare publisher. Resolve identical source before allocating a new unique decimal string ID using cryptographic randomness (16–20 digits), check registry/projects/<id>.json and projects/<id> for collisions. Never convert it to a JS number.
5. Follow the build, release and delivery gates below. Keep working through build errors when authorized; don't claim to have run tools you cannot access.

## Read
- [Engine capability map](knowledge/capabilities.md)
- [Native API and hooks](knowledge/native.md)
- [Branding and assets](knowledge/branding.md)
- [Build and delivery](knowledge/build.md)
- [GitHub Actions workflow](knowledge/ci.md)
- [Quality and security](knowledge/quality.md)
- [Registry contract](registry/README.md)
- [Terminal commands](terminal/README.md)
- [Official docs](https://docs.geode-sdk.org/)
- [Official bindings](https://github.com/geode-sdk/bindings)
- [Official example](https://github.com/geode-sdk/example-mod)

## Delivery gate
Require successful compilation of the exact commit, a real .geode artifact, package metadata verification, a release asset and matching SHA-256 and registry record. A compiled build is not runtime-tested. State the runtime test status separately. Only after the registry points at a verified build, give the user exactly:
`geodex install <project-id>`
For an active reviewed source, return the ID and label it source-only; the native developer preview can build and locally install it after consent and verification. For legacy compiled releases use `geodex update <project-id>`. If CLI isn't installed, point to terminal/README.md and the official project landing page. No fake IDs or example commands represented as live installs. Never instruct users to disable antivirus, bypass execution policy or load unreviewed binaries. Keep mods fair: don't award legitimate completion for modified attempts.
