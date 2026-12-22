# android-tui

[![CI](https://github.com/madushas/android-tui/actions/workflows/ci.yml/badge.svg)](https://github.com/madushas/android-tui/actions/workflows/ci.yml)

Terminal UI (Go + Bubble Tea) for Android emulators **and** real devices: AVD/ROM management, adb connections (QR pairing),
package manager, device profiling, reversible optimisation tweaks with a rollback journal, debloat with snapshots,
process view, screenshot/UI-dump tools, logcat, settings diff. Scriptable CLI included. Formerly `emu` (no alias kept).

The interface is a device cockpit: one device list, five rooms (**Monitor · Manage · Optimize · Tools · Host**), a `:`
command bar over every action, and an activity rail. Changes are planned before they run and recorded on a timeline you
can rewind.

```
make build && ./bin/android-tui      # TUI (needs adb; android CLI optional)
make test                            # vet + unit tests
make lint                            # golangci-lint v2 (install it first)
make ci                              # everything CI runs: privacy check, gofmt, vet, tests, race detector, smoke test
make privacy-check                   # run before committing: no device dumps, serials, IPs, logs or notes in the tree
make smoke                           # TUI smoke test in a pty against the fake phone (python3 + pyte)
make demo                            # fake device, no phone needed
sh scripts/collect-device-info.sh    # read-only real-device dump for fixtures
```
Keys: `1/2/3` devices · snapshots · main panel · `l`/→ into the main panel · `{ }` room · `[ ]` tab · `:` command bar · Ctrl-P palette · Ctrl-Z undo · `Z` zoom · `?` help
Common keys: `j`/`k` or arrows move · `g`/`G` or Home/End top/bottom · `/` filter · `r` reload · `Enter` activate · `Esc` back

## Screens

Real pty captures of the demo device (`make demo`), taken with `scripts/dev/pty_drive.py` at 150×40 - Monitor room with a
phone selected and the activity rail on the right:

```
 ◆ Pixel_7  device  TEST-DEVICE-001  · adb                                                                                         CPU  15%  MEM  85%
┌─ [1] Devices ──────────────────────────┐┌─  Monitor │ Manage │ Optimize │ Tools │ Host  ───────────────────────┐┌─ Activity ───────────────────────┐
│ ○ Pixel_9                      36·play ││ Overview │ Props │ System │ Diff                                     ││ 02:07:00 android-tui 8679514-dir…│
│ ○ Tablet_A                     36·play ││ ◆ Pixel_7  device   TEST-DEVICE-001   [usb]                          ││                                  │
│▸◆ Pixel_7                          usb ││ ZTE Blade A73 · Android 14 (API 34) ·                                ││                                  │
│                                        ││ CPU  ███████░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░  14.6%         ││                                  │
│                                        ││                                                                      ││                                  │
│                                        ││                                                                      ││                                  │
│                                        ││                                                                    ▄ ││                                  │
│                                        ││ MEM  ████████████████████████████████████░░░░░░ 18.1G/21.3G  85%     ││                                  │
│                                        ││                                                                   ▄▄ ││                                  │
│                                        ││                                                                   ██ ││                                  │
│                                        ││                                                                   ██ ││                                  │
│                                        ││ NET  ↓ 25.9K/s     ↑ 249.6K/s                                        ││                                  │
│                                        ││    ↓                                                               ▁ ││                                  │
│                                        ││    ↑                                                               █ ││                                  │
│                                        ││ UP   13h 35m   (sampled every 2s)                                    ││                                  │
│                                        ││                                                                      ││                                  │
│                                        ││ ─ Device ─────────────────────────────────────────────────────────── ││                                  │
│                                        ││ Build    BLADE-14.0.1                                                ││                                  │
│                                        ││ Screen   1080x2400 @ 420dpi                                          ││                                  │
│                                        ││ Locale   en-US                                                       ││                                  │
│                                        ││ Type     user  (adb root works on 'userdebug'/'eng' images)          ││                                  │
└─────────────────────────────── 3 of 3 ─┘│                                                                      ││                                  │
┌─ [2] AVD snapshots ────────────────────┐│ ─ Profile ────────────────────────────────────────────────────────── ││                                  │
│ (emulators only)                       ││ Class    handheld · unisoc · API 34 · shell                          ││                                  │
│                                        ││ Brands   zte, nubia                                                  ││                                  │
│                                        ││ Changes  0 revertible  (see the Journal tab)                         ││                                  │
│                                        ││                                                                      ││                                  │
│                                        ││ ─ Next steps ─────────────────────────────────────────────────────── ││                                  │
│                                        ││ • Debloat: see which known bloat packages are on this device  [b]    ││                                  │
└────────────────────────────────────────┘│ • Wireless debugging is available (Android 11+): Host room › pair by…││                                  │
┌─ Host ─────────────────────────────────┐│ • 1 Android SDK update(s) available — palette › SDK updates & mainte…││                                  │
│ CPU ███░░░░░░░░░░░░░░░░░░░░  15%       ││ • No optimisations applied yet — Tweaks lists what fits this device …││                                  │
│ MEM ████████████████████░░░  85%       ││                                                                      ││                                  │
│ EMU 0 active · 0B RSS                  ││                                                                      ││                                  │
│ DSK 7.3G free (AVD volume)             ││                                                                      ││                                  │
│ KVM ✓ ok   ⬆ 1 SDK update(s): u        ││                                                                      ││                                  │
└────────────────────────────────────────┘└───────────────────────────────── Monitor › Overview · adb · Pixel_7 ─┘└────────────────────── 1 entries ─┘
 s start  S screenshot  I install apk  t shell  b/o/J/z next steps  ↑↓ scroll  : command  Esc back  ? help
```

More captures: [command bar](docs/captures/command-bar-150x40.txt) · [narrow terminal 80×24](docs/captures/narrow-80x24.txt).
The full-resolution captures are in [docs/captures](docs/captures).

## Mouse and keyboard
Everything works with the keyboard, the mouse, or both. Lists move with ↑/↓ (j/k), PgUp/PgDn, Home/End; Enter activates;
`.` or Ctrl-O (or a right-click) opens a context menu on any list, tab or pane — including per-app actions in the package list;
a double-click is Enter; the wheel scrolls (also inside the palette and pickers); confirmation dialogs have clickable buttons.

## Power users: rootAVD
Optionally, android-tui can drive the third-party [rootAVD](https://gitlab.com/newbit/rootAVD) script to root an emulator with
Magisk. It is **not bundled**: point `ROOTAVD` in the config (or `ANDROID_TUI_ROOTAVD`, or `--script`) at your own copy.
android-tui keeps a one-time backup of the stock ramdisk, asks for a typed confirmation (the ramdisk belongs to the system
image, so every AVD using that image is affected), runs the script on your terminal, verifies that the ramdisk changed and can
restore the original: palette › *Root AVD with rootAVD…* / *Restore stock ramdisk*, or `android-tui rootavd <avd> [--status|--restore]`.

## Contributing
Never commit device dumps, serials, IP/MAC addresses, logs, screenshots or personal notes: use reserved example values
(`192.0.2.x`, `TEST-DEVICE-001`) in fixtures and keep real captures in the git-ignored `.local/` directory.
`make hooks` runs the checks before every commit. Domain terms: [CONTEXT.md](CONTEXT.md). Design decisions: [docs/adr](docs/adr). Release routine: [docs/RELEASING.md](docs/RELEASING.md).
Community debloat lists (UAD-NG and Muntashir Android Debloat List) can be downloaded directly inside the TUI:
open **Debloat** and press `c` (or use the action palette → “Download community debloat list…”). You can also
import local JSON files/folders with `android-tui debloat import <file-or-dir> [pack]` or download from the CLI
with `android-tui debloat download [uad|muntashir|all]`. Lists are stored only in your user config, are never
redistributed with android-tui, and unsafe entries are skipped.
`make privacy-check` enforces this and runs in CI. Source files stay under 600 lines and functions under 100 (`make size-check`):
split by responsibility instead of growing a file.

## Releases
Tagging `vX.Y.Z` builds Linux and macOS (amd64/arm64) archives with checksums via GoReleaser (`.github/workflows/release.yml`).
Local equivalent: `make dist`. Windows is not supported (the code uses Unix-only syscalls).

## License
Apache-2.0 — see [LICENSE](LICENSE).
