# Brand and package
Every project should have an original name, short description, unique stable developer.mod identifier, version, supported platforms, and a recognizable original icon. Avoid copying official brands or copyrighted assets without permission. Don't confuse project ID with Geode mod ID.

Standard source tree:
- mod.json: metadata, SDK/game versions, settings, resources, dependencies.
- CMakeLists.txt: SDK-backed build configuration.
- src/: C++ code.
- logo.png: real PNG mod icon, root level.
- about.md: user-facing features, controls and limitations.
- resources/: licensed images, fonts or sounds when needed.
- tests/: standalone logic tests where feasible.

Design icons as original art (recommend square 256×256 PNG with transparency, readable at 32 px; verify actual package requirements in official docs). An agent with image tools can create one or render original SVG to PNG using available tooling. Verify PNG signature and dimensions. Do not rename SVG to PNG. Include required resources in mod.json according to the pinned SDK schema. Never invent metadata keys.

Sources:
- https://github.com/geode-sdk/docs/blob/main/getting-started/create-mod.md
- https://github.com/geode-sdk/docs/blob/main/mods/configuring.md
- https://github.com/geode-sdk/docs/blob/main/mods/resources.md
