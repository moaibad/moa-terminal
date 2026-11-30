# Tabs and the terminal

A tab per session, the plain Terminal tab, and what the terminal view does.

- Many tabs, `Ctrl+Tab` / `Ctrl+Shift+Tab`. **Drag a tab** to reorder; the window keeps the order by session id across restarts (`moa.tabOrder`). A tab, like a sidebar row, is highlighted as one shape: its label and × draw no block of their own. The bar's **+** opens either a **new session** (a project, then a provider) or a **Terminal**: a plain shell (provider `shell`, built-in profile `terminal`: PowerShell 7 when installed, else Windows PowerShell, else cmd; Ctrl+C is its Stop) in a project's folder or, without one, the user's home folder (built-in project `_home`). Neither built-in is listed with the projects or the agent profiles. A terminal tab has a console icon, is named by its folder, is the terminal alone, and closing it while it runs asks first (a dev server in it stops).

- Agents without a chat view open on the terminal and hide the toggle.

- Terminal: colors, resize, clickable links, Windows Terminal–style copy/paste.
- Closing a running tab asks for confirmation. Exited tabs are marked with **Run again** / **Close**.
