# Dash Chaos v0.5.3 — Geodex-ready source candidate

Windows / Geometry Dash 2.2091 / Geode 6.0.0. Source only; the adapter has not been compiled or run in this environment.

## Changes in v0.5.3
- Disable clears offline event rows, counters, status text and simulator state; re-arming starts a fresh grace period. The manual size safety lock remains in effect until unlocked.
- The size-death guard now counts consecutive early size-related deaths and ignores intervening unrelated deaths.
- Original 256×256 PNG package icon for Geodex validation.

## Inherited v0.5.2 changes
- Follow rows now show `+ Followed - Name in level`; gift and milestone rows retain the trigger and resulting effect, while non-milestone likes display only the count. Enlarged avatars and event text, added space between rows, and adjusted panel anchoring and scrolling.
- Compact event rows: avatar, username, time, event icon, and short event description. Removed repetitive event notices and verbose feed status. Offline labeling and safety notices remain.
- A custom dark control panel and 4:3 rounded event feed with Arial text, timestamps, original sample avatar and event icon art, bounded scrolling rows, and configurable 50–75% panel opacity (65% default).
- A short original sound on accepted simulated events; configurable in settings. Follow and likes simulation remain available. The feed is explicitly labeled offline; gift names, icons, viewers and profile pictures are fictional test data, not actual account data.
- Follow text starts just outside the forward screen edge in world space and is removed after passing out of view, with a timeout for stationary cameras. Avatar takeover overlays a sample avatar on the player until replacement or death; it is not a true native icon texture replacement.
- Normal-mode offline sandbox is allowed on local levels in My Levels; practice mode remains available for other levels. Native test-mode flag is latched on local normal-mode sessions to avoid ranked credit. Actual stat isolation has not been runtime verified; do not treat this as release-ready.
- Mini/giant scale changes run on transitions, not every frame; dead-player restoration is skipped; events wait 1.5 seconds after respawn; automatic simulation and pending size-related effects stop after repeated early size-related deaths. Unlock size manually in the panel. Unrelated events remain queued. This is a candidate fix, not proof the reported death loop is gone.

## Cloud Shell build
Upload/extract this source as `~/Dash-Chaos-v0.5.3-source`, then run:

```sh
cd ~/Dash-Chaos-v0.5.3-source && docker run --rm -v "$PWD:/code" -w /code ghcr.io/geode-sdk/geode:windows-6.0.0 build win && cloudshell download "$PWD/build-win/formline.dash-chaos.geode"
```

Close Geometry Dash before replacing the old mod and keep a backup. Open a local test level in normal mode, pause, open Dash Chaos and start the simulator. Resume to execute queued events. Test follow text, avatar overlay, mini, likes, death resets and sound independently first.

## Validation and limitations
Four standalone C++ test suites passed, including 11,000 randomized engine trials and new respawn/queue regression tests. Windows build and runtime are unverified. This is still an offline simulator, not LIVE integration. Only 15 local effect types are represented; giant and avatar are visual approximations, exact resurrection and other approved effects are not implemented. Asset and UI rendering, sound playback, native test-mode behavior, portal priority and Mini fix require runtime checks. No real gift or payment processing, real profile downloads or account connection.
