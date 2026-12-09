# Preview panel

What a file link in a conversation opens, how links name lines, where images and videos may come from, and how terminal tabs live in the preview panel (the Outputs).

## File links

Paths in replies are links. What a session most often writes for the user to read (a Markdown report, a plan, a log) should stay in the workbench on every device, so a link opens in the preview panel whenever the browser can show the file, and locates it in the file list otherwise. Links never open the desktop file manager directly, because that is a window outside the page.

- **What the browser can show opens in the preview panel:** images, video, HTML, PDF and SVG; Markdown, drawn with the conversation's renderer (no HTML run; links and images relative to the file); and text (JSON, logs, source code, configuration), shown highlighted. A link is classified by its name. The panel then asks the server whether the file really is UTF-8 text up to 1 MB (the editor's limit) before drawing it so, and shows anything else as the browser would. Text is read through the page's own API rather than a preview origin, so it works on every device.
- **Anything else is located in the file list.** Archives, audio, binaries and folders open the **Files** tab at the item's folder, with the item marked and scrolled to. The server resolves the path as it does for previews (`GET /api/resolve`), and lists the item even where the list hides such entries (`files?show=`). The button beside a path chip locates too.
- **The file manager is reached from the file list.** Each entry has a menu (right click, long press on touch screens, the context-menu key or Shift+F10) with **Download** and, in a browser on the workbench computer, **Open in system file manager**. Away from that computer the file manager would open where nobody sees it, so only **Download** is offered. The media viewer keeps its own button.
- **Previews, text, editing, downloads and the file list stay within the session's launch directory.** Only images and videos are shown from anywhere (see below).

## Line references in links

Both CLIs cite code as a path followed by a line, as editors do (`[x](/project/src/fx.gd:127)`), so a link may name lines.

- **A link's trailing line reference is read off the path.** `:12`, `:12:5`, `:12-20`, `:12:5-20:3`, and GitHub's `#L12`, `#L12C5`, `#L12-L20` name a line or range; columns are ignored. The path without it is what is previewed or located. Only links that open in the preview panel use the lines. Inline code that names a path is unchanged.
- **A text file in the panel shows numbered lines.** Each line of the highlighted block is its own element with its number drawn beside it, not part of the text, so copying is unchanged. A token spanning lines keeps its color on each. Long lines scroll sideways and never wrap.
- **The lines a link named are marked and scrolled to,** centred, on every opening of the link, even when the tab is already open. Opening the file without lines clears the mark. The lines belong to the opening, not to the tab the server keeps.
- **A Markdown file opened at a line shows its source,** numbered like any text file, since the drawn document has no lines to point at. Opened without one, it is drawn.

## Images and videos from anywhere

Agents often put what they show the user outside the session's folder: screenshots and comparisons under `/tmp`, images Codex generated under `~/.codex/generated_images/<thread>/`. The agents already read and write anywhere the user can, and every `/api/` route is behind the workbench's sign-in, so images and videos are shown wherever they are.

- **`/api/media` serves images and videos from any path a session wrote:** absolute (or `file://`), or relative to where the agent was, else to the launch directory; symlinks are followed.
- **What it serves is limited by type, not place.** The file is sniffed as a raster image or a video (no SVG, no HTML, which open only in the isolated preview origin), images up to 32 MB, sent under a sandboxing CSP.
- **The page asks for media outside the working directory by its absolute path** (thumbnails, Markdown images, links that open the viewer). Such items carry no path in the launch directory, so the viewer offers no Show in Files or Download for them.
- **An image that does not load says why.** The page asks the server for its status and shows "not found" or "not an image" beside it, and the viewer says the same.

## Tabs

The preview panel keeps what a session opens as tabs. File and service tabs are light: the six most recently opened are kept, and a tab's page loads while it is shown and is gone when it is not. Text drawn in a tab lives only in that tab's view and is released with it. Terminal tabs are kept besides those six.

## Terminal tabs

Checking what an agent did often needs a shell in the session's folder, from any device. What runs in it (a build, a server, an editor) must keep running whether or not its tab is shown, the page is reloaded or the device changes, so a terminal tab lives until it is closed (`internal/workbench/terminal.go`).

- **A terminal is a tab in the preview panel.** **New terminal** after the tabs starts a shell in the session's folder on a pseudo-terminal: a login shell with creack/pty on Linux and macOS, PowerShell (else the command prompt) with ConPTY (UserExistsError/conpty) on Windows. The page draws it with xterm.js and attaches over a WebSocket (coder/websocket).
- **Only an explicit close ends it.** Closing its tab (asked first while its shell runs) ends the shell and everything in its session, nohup'd programs included; on Windows, its Job Object. Hiding the panel, switching tabs or sessions, reloading, or opening more tabs never ends it. A terminal also ends when its shell exits, its session is deleted, or the workbench stops; its tab then says so and offers a new terminal there.
- **Resources are taken as needed and all given back when it ends.** With no terminal, nothing runs. A terminal holds its process, the pseudo-terminal, one reader and its output history, which grows with output up to 1 MiB. In the page, the xterm code loads when a terminal is first shown, and a view (xterm, socket, observers) exists only while its tab is shown; attaching again replays the history. Ending a terminal frees all of it; an exited one is remembered only by its exit status until its tab closes.
- **Limits:** up to 8 terminals per session and 32 in all. A page that falls behind is dropped and reconnects.
- **Same access as the agents, with its own safeguards.** Any signed-in device may open terminals, the same rule as sending tasks. The WebSocket upgrade checks the page's origin, since browsers send cookies with cross-site WebSocket requests. Each socket ends as soon as the sign-in that opened it does, so signing devices out or narrowing access ends their sockets at once. Output stays in memory only, and input is never logged. Opens and ends are recorded (time, session, terminal, device as "this computer" or a one-way mark of the sign-in) for 7 days, and shown, collapsed until opened, in Settings → Access & security.

## Trade-offs

- Opening the file manager takes one more step (locate, then the menu), on purpose.
- Files over 1 MB are not drawn as Markdown or highlighted.
- A file whose name really ends in `:<digits>` cannot be linked by that name; it stays reachable from the file list.
- Any signed-in browser, including one coming through a tunnel, can view any image or video the workbench's user can read, by naming its path. Sign-in is what protects them; this was chosen over listing which images a session viewed.
- A terminal is a shell with the workbench user's rights, reachable from every signed-in device, including through a tunnel.
- Terminals are the workbench's children: a long build or server survives the page and the device, but ends with the workbench. After a restart their tabs say they ended.
- Each terminal keeps up to 1 MiB of history in memory.
- Windows needs ConPTY (Windows 10 1809 or later).
