# 6. One workspace, organized in rooms

Status: accepted

The TUI kept two parallel workspaces, one for emulators and one for adb connections, each with its own mode list, tab
index and last-tab memory. Every feature had to be duplicated across both, and the same device could be reached in two
different ways depending on which list had focus.

We now keep one device list (emulators and adb connections in one selectable list) and one workspace with five rooms:
Monitor, Manage, Optimize, Tools and Host. Rooms group the existing tabs; `{ }` switches room and `[ ]` switches tab
inside it. The selection is a single clamped index into the merged list.

Consequences: a target is chosen once and every tab follows it; a new device tab is written once; AVD-only and
connection-only features live in the Host room instead of forking the whole workspace. The cost is that Host-only
actions are one room away from a device tab, and the merged list mixes two kinds of target, so actions that need one
kind check the target type before running.
