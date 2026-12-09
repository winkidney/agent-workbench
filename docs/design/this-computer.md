# This computer

What the workbench does to the computer it runs on: keeping it awake while it runs, and installing a new release and restarting from Settings → About.

## Keeping the computer awake

Agents use the display of the computer the workbench runs on: browsers with a window, screenshots, game engines. When that computer locks its screen after some idle minutes, they have no display left, and the work falls back to a virtual one (Xvfb), which costs CPU and does not behave the same. Turning sleep off in the system settings does not stop the screen from locking.

- **Two switches in Settings → General, under "This computer":** Prevent system sleep, and Prevent screen lock. Both are off by default. They are kept with the other preferences (`PATCH /api/preferences` with `preventSleep`, `preventLock`), and apply to the computer the workbench runs on, whichever device changes them.
- **No guess about work.** While the workbench runs and a switch is on, the hold stays, whether or not an agent is working. The user decides with the switch. Turning it off, or stopping the workbench, releases it.
- **What the page shows:** under each switch, how the computer holds it now (for example `On · via logind + desktop power management`), or why it could not (no session bus, a desktop with no inhibition).
- **A lost hold is taken again.** The workbench's sweep, every 15 seconds, takes again a hold that was lost or failed, for example after the user signs in again (`internal/workbench/keepawake.go`).

## How each platform holds it

Every hold ends with the workbench's process, so a crash never leaves one behind: the descriptor, the bus connection or the child goes with it.

- **Linux, sleep:** a logind `block` inhibitor (a file descriptor), plus the session's `org.freedesktop.PowerManagement` inhibition where the desktop has one (KDE).
- **Linux, screen lock:** `org.freedesktop.ScreenSaver.Inhibit`, which the screen locker serves (KWin on Plasma), else the GNOME session manager's idle inhibition. Both are tied to the bus connection that asked, so each hold keeps its own connection.
- **macOS:** `caffeinate -i` (sleep) and `caffeinate -d` (display, which starts the screen saver and the lock), each with `-w <workbench pid>`.
- **Windows:** `SetThreadExecutionState` with `ES_SYSTEM_REQUIRED`, plus `ES_DISPLAY_REQUIRED` for the screen, from a goroutine locked to its own thread.

D-Bus goes through `github.com/godbus/dbus/v5`, the library most Go programs use for D-Bus; it adds no cgo.

## Installing a release

`agent-workbench update` installs the newest release (`cmd/agent-workbench/update.go`), so that a workbench used from a phone or another computer can update without a terminal on the workbench computer.

- **Which release.** It reads the newest release from GitHub, as Check for updates does. Given `--to` (as the About tab does, having just found it newest), it takes that release without asking again.
- **When GitHub's API refuses.** The API answers 60 times an hour for each network address without sign-in, and a network shared by many uses that up (403 or 429). Then the check reads the tag from where `github.com/…/releases/latest` redirects, and the files are at `releases/download/<tag>/<name>`; neither counts against that limit. After a refusal for the limit, the API is not asked again until GitHub says it resets.
- **Checked before anything changes.** It downloads this platform's archive and `checksums.txt` from that release (at most 200 MB) and checks the archive's SHA-256; on a mismatch it stops, having changed nothing. It takes only the program (and on Windows its windowless twin) from the archive's top level, and checks the program prints the version it should.
- **Installed the same way as by hand.** It keeps the program in use beside it (`agent-workbench.previous`) and runs the new program's `install` for the same instance (data directory, name, address, and the variables the service was given). `install` stops the workbench, replaces the program and starts it again.
- **A failed update puts the previous version back.** If that install fails, or the workbench that answers afterwards is not the new version, it runs the kept program's `install`.
- **Each step is recorded** in `update.json` (read by the About tab) and `update.log` in the data directory.

## Install and restart from About

**Install and restart** appears in Settings → About beside a newer release, and runs the update apart from the workbench, since the update stops the workbench it was started from.

- **Started from a copy.** The workbench checks it can update itself, writes `update.json`, and starts `update` from a copy of its own program in the data directory, because the installed program is replaced while the update runs, and Windows cannot replace a running program.
- **Outliving the workbench.** On Linux under systemd it runs as a unit of its own (`systemd-run`), because stopping the service ends every process in it. On macOS it runs in a session of its own, outside the launchd job's process group. On Windows it runs outside the workbench's job, without a console.
- **Only the program the workbench names.** The workbench passes the path of the program it runs; the update replaces only that one, and refuses if the installed program is another copy.
- **One update at a time.** Another request while one runs is refused, unless the running one has said nothing for ten minutes.
- **Sessions are named first.** Before it starts, the page names the sessions working or waiting for the user and asks. With engines as systemd units they keep running; with child processes their current turns stop.
- **The page follows it.** It reads About again until the new workbench says how it went: updated from which version to which, or why it failed.

## Where updates are not offered

- **A program a package manager installed** (under `/usr` or `/opt`) is updated with that package manager, and the About tab says so instead of offering the button.
- **A workbench not installed to start at login** has nothing to restart into, and says so.
- **A development build** cannot tell which release is newer.
- **Only when asked.** Nothing checks or installs on its own.

## Trade-offs

- With Prevent screen lock on, a computer left alone stays unlocked while the workbench runs. The hint says so, and the default stays off for that reason.
- A workbench without a desktop session (a server over SSH) has no session bus: Prevent screen lock shows the error, and Prevent system sleep still works through logind.
- Each workbench instance holds its own; two instances with a switch on show two entries in the desktop's list.
- The download is checked against the release's own checksums. That protects against a damaged or cut-off download, not against a release published by someone else on the same repository.
- A workbench updates from any browser that can open its settings, including another device that has access.
- The full update path is exercised on Linux; on macOS and Windows it is covered by unit tests and the release's CI tests.
