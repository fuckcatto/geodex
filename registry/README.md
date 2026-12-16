# Registry v1
One record per project at registry/projects/<id>.json on main. IDs are decimal strings of 16–20 digits, first digit nonzero. Never use numeric IDs. A missing record means not published, not a temporary or guessed download.

Record fields: schema (1), id (string), name, modId (Geode ID), version (v-prefixed or plain semver), gd (exact game version), geode (exact SDK target), platform ("win"), asset (GitHub Releases URL under this repository), sha256 (64 lowercase hexadecimal), commit (40 hex), logs (actual GitHub Actions run URL), runtimeTested (boolean). The file must describe a successful, reviewed build. GitHub release tag is project-<id>-v<version without v>. Asset is <modId>.geode. Updates replace the record only after a new successful release. Keep previous release assets for rollback/audit. The CLI retains a local backup for rollback.

No central server; maintainers review commits. Public repo means public packages and metadata. Do not register private or confidential mods here. See schema.json. No sample IDs are published as real projects.
