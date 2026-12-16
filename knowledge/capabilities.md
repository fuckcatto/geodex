# Capability map
Use this as a design discovery checklist, not a promise that every feature exists as a stable API.

| Domain | Possibilities | Inspect first |
|---|---|---|
| Gameplay | size, gravity, modes, input, speed, collision, practice checkpoints, platformer controls | PlayerObject, GJBaseGameLayer, PlayLayer |
| Levels | objects, portals, trigger state, moving groups, camera, editor tools, level metadata | GameObject, EffectGameObject, LevelEditorLayer, EditorUI |
| Interface | menus, popups, custom HUDs, layouts, scroll views, settings, keybinds | MenuLayer, PauseLayer, UILayer, Geode UI utilities, node IDs |
| Graphics | sprites, animation, textures, shaders, particles, camera effects | Cocos2d, shader state, resource docs |
| Audio | licensed sound cues, music-related UI, volume controls | FMOD bindings, game audio engine, resource support |
| Persistence | mod settings, local saves, configuration migration | Geode settings and saved values |
| Network | authorized HTTP APIs, asynchronous requests, offline fixtures | Geode web utils, platform terms, consent |
| Accessibility | contrast, readable labels, reduced motion, configurable sounds and input | UI layouts, settings |
| Utilities | logs, diagnostics, local sandbox, import/export of validated data | Geode logging, file APIs |

Classic and platformer modes differ; dual mode has two players. Death, level exit, pause, portals and checkpoints affect state. Use separate state machines and adapters. No fixed memory offsets or guessed fields. Don't manipulate online scores or claim a modified run as legitimate. No account-token harvesting, invasive telemetry, or unauthorized network access.

Official references: https://docs.geode-sdk.org/ and https://github.com/geode-sdk/bindings .
