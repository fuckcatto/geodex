# Native implementation
Pin exact SDK and game version in mod.json and inspect the generated headers for that pair. The bindings repository uses game-specific directories, e.g. bindings/2.2091. Generated headers are the definitive compile-time contract. Avoid examples from older versions without checking signatures.

## Hooks
Include <Geode/Geode.hpp> and the relevant <Geode/modify/Class.hpp>. Use $modify with an exact signature. Call the original method once unless intentional documented replacement. Preserve return values and lifecycle. Never guess fields; search generated headers or .bro bindings first. Use per-instance Fields instead of unmanaged global pointers. Keep UI work on the game thread; asynchronous networking must not block it. Clean up callbacks and nodes when a scene exits. Use stable node IDs where available rather than child indexes.

## UI
Use readable scalable text, anchored layout and predictable focus. Native popups or custom Cocos layers are possible; test scaling, touch/controller where supported and multiple aspect ratios. Set unique node IDs. Design accessible color contrast and reduced-motion options. Don't cover critical game controls.

## Gameplay
Record only state you own; distinguish native level changes from overrides. Restore or discard effects on death/reset/exit as appropriate. Check compatibility per game mode and game version. Do not alter legitimate progress, leaderboards or achievements for modified runs. Test clean runs before and after mod activation.

## Version checks
For GD 2.2091/Geode 6.0.0 the previous Dash Chaos build log confirmed PlayLayer::init(GJGameLevel*, bool), not a three-argument signature. Do not generalize this to future versions. A missing PlayerObject member is a signal to inspect bindings, not to invent an alternative.

Official references:
- https://github.com/geode-sdk/example-mod
- https://github.com/geode-sdk/docs/blob/main/tutorials/modify.md
- https://github.com/geode-sdk/docs/blob/main/mods/guidelines-tips.md
- https://github.com/geode-sdk/bindings
