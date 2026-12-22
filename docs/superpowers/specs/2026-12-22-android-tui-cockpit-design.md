# android-tui cockpit redesign

Status: approved in conversation, 2026-12-22.

## Why

android-tui is feature-rich but organized like its code: eighteen tabs in up to
five modes, each feature in its own room, each action its own modal chain. A
device manager should be organized like a *device*: one persistent target, a few
stable rooms, a command language, and a visible history of everything done to
it. This redesign keeps the terminal medium, the Go/Bubble Tea stack and the
existing engine; it changes the product around them.

## Goals

- Make the selected device the constant context instead of "whatever is focused".
- Replace the mode/tab matrix with four stable rooms plus host-level views.
- Make every action reachable as a command, and the UI teach that language.
- Make undo and change history the primary safety model.
- Never mutate a device without a previewable plan.
- Keep the single Go binary, CLI parity, local-first privacy and zero new
  dependencies.

## Non-goals

- Not a GUI or web app; it stays a terminal UI (Linux and macOS, ADR 0004).
- No new third-party dependencies (ADR 0003 style: build what is small).
- No cloud sync, accounts or telemetry.
- No rewrite of the tweak/debloat/journal engine - it is reused as is.

## Anti-goals

What would make this a failure even if it technically works:

- More concepts than today (the redesign must reduce navigation, not add layers).
- A command bar that is a second, divergent way to do things.
- Undo that is a hidden tab again.
- A cockpit that only works on a 200-column terminal.

## The shape

```
┌────────────────────────────────────────────────────────────────────────────────────────────┐
│ ● Pixel 9   USB · Android 14 · shell   CPU ▁▂▅█ 12%   MEM ███░ 64%   BAT 87%   [1/3]        │
├──────────────┬─────────────────────────────────────────────────────────┬───────────────────┤
│ DEVICES      │ MONITOR · MANAGE · OPTIMIZE · TOOLS                     │ ACTIVITY          │
│ ● Pixel 9    │ ─────────────────────────────────────────────────────── │ 14:02 ✓ disabled  │
│ ◆ 192.168.1… │                                                         │   com.foo (3)     │
│ ○ Pixel_9    │        <room content: list │ detail │ actions>           │ 14:01 ✓ anim 0.5× │
│              │                                                         │ 13:58 ! didn't    │
│              │                                                         │   stick: …       │
├──────────────┴─────────────────────────────────────────────────────────┴───────────────────┤
│ : command   / search   ? keys   Tab pane   Ctrl-Z undo   U timeline                         │
└────────────────────────────────────────────────────────────────────────────────────────────┘
```

### 1. One device context

Emulators and adb connections are one Device list with a type glyph (AVD, USB,
Wi-Fi, saved). The header always shows the selected device: state, transport,
Android version, privilege and live vitals. `Space` pins devices for batch work
and comparison.

### 2. Four rooms, not eighteen tabs

| Today | Tomorrow |
|---|---|
| Overview, Props, System, Diff | **Monitor** - health, profile, searchable props, services, settings diff |
| Apps, Procs, Files, Screen | **Manage** - packages, processes, files, screen/UI inspector |
| Tweaks, Debloat, Control, Journal | **Optimize** - every mutation through one preview → apply → timeline pipeline |
| Logcat, Shell, Tools | **Tools** - streams, shell, dumpsys |
| AVD, Images, Connect | **Host** - emulators, system images, SDK, pairing/connect (global view) |

The `{ }` mode / `[ ]` tab matrix goes away. Rooms are the only navigation
concept; each room keeps a list ↔ detail split with a consistent action footer.

### 3. A command language

`:` opens a command line with completion from live state (package names, tweak
ids, settings keys, paths). Every UI action prints its equivalent command in the
footer, so the UI teaches the language. The future `internal/app` layer makes the
same verbs callable from the TUI, the CLI and a `--json`/script mode; a session
can be exported as a replayable script. The palette, context menus and help are
generated from one action registry (context menus already derive from key hints,
ADR 0005; help is the missing piece).

### 4. The timeline

The journal already stores every change with the value it replaced, grouped,
verified and revertible. It becomes a permanent right rail: a chronological feed
of changes, tasks and failures with before → after, per-device filtering, one-key
revert per entry, and "restore to this point". Snapshots appear as checkpoints on
the same timeline.

### 5. Plan before apply

Tweak packs already carry `risk: safe | caution | risky`, and the op engine reads
the current value before writing. Every mutation can therefore show a plan: each
op's command, current → new value, reversible or one-shot, and its impact. A
preference controls always / risky-only / never.

### 6. Streams are panes

Logcat, shell, downloads and long tasks become docked tabs in a bottom drawer
with activity badges; you keep working while they run. Modals stay for decisions.

### 7. One search

`/` becomes a device-wide spotlight over packages, files, properties, settings,
commands and snapshots; results jump to the owning room with the item selected.

### 8. Multi-device

Pinned devices can be compared (profiles, settings, packages) or acted on as one
batch with a single plan and one journal group.

### 9. Setup as onboarding

When adb, the SDK or the emulator are missing, the first screen is a checklist
with install commands and a re-check key, not a toast.

### 10. Visual language

One accent, one glyph vocabulary with an ASCII fallback, right-aligned metadata,
no boxes inside boxes, a real high-contrast theme, and an honest narrow layout:
80×24 single column with a room strip.

## What stays

Single Go binary · Bubble Tea · `core`/`ui` split · the journal with previous
values · embedded JSON packs · CLI parity · QR pairing · opt-in rootAVD with
typed confirmations · privacy-first local state (0600/0700) · the CI discipline
(privacy, size, smoke, race, govulncheck).

## What goes or folds

The mode/tab matrix · the separate command-log panel (into Activity) ·
hand-maintained help text (generated from the registry) · the mixed Screen tab
(split into screenshot viewer and UI inspector) · duplicate helpers such as
`safeName` vs `SafeName`.

## Milestones

1. **Cockpit shell** - unified device list, rooms, header bar, activity rail,
   command bar, help from the registry. (This plan.)
2. **Safety rails** - plan previews, timeline revert-to-point, AVD path
   containment. (This plan.)
3. **Streams and performance** - docked stream drawer, one persistent
   `adb shell` per device, `adb track-devices`. (Own plan.)
4. **Power** - multi-device compare, session export, playbooks, ASCII glyph
   fallback. (Own plan.)

## Decisions left to the builder

- Exact panel widths and breakpoints (design suggests: activity rail ≥ 120 cols).
- The command grammar's first verbs (the shell milestone ships completion over
  the action registry; typed arguments arrive with the app layer).
- Whether the activity rail auto-hides in narrow layouts (it should).
- Key choices for new toggles (`L` for the activity rail, `:` for the command
  bar, Ctrl-P for the palette).
