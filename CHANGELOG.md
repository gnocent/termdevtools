*(Version française : [CHANGELOG_fr.md](CHANGELOG_fr.md))*

# Changelog

## 0.9.5 (beta) — December 2026

**In one sentence**: `Ctrl+D` compares the result with the previous run of the same request, and highlights what changed.

### What's new

- **Comparison with the previous run (`Ctrl+D`)**, from either panel: the result switches between the raw answer and its comparison with the last execution of the same request — the values that changed and the new lines in reverse video, what is gone counted in the status bar, `_cat` lines matched by their key. To see what a setting, a reindex or an upgrade did, without comparing by eye. Another `Ctrl+D` goes back to the raw answer.
- **Offered when it applies**: after an execution that has a previous one, the status bar says `Ctrl+D: compare with 14:02:26`; the title of the panel says what is compared to, and the status bar tells when the HTTP status differs (`HTTP 404, was 200`).
- **Same request** means the same method, path and body as sent, variables replaced. Kept in memory only, the last answer of each request, per connection: 50 requests at most, answers above 1 MiB not kept, everything lost on quit. Executions with no answer (abandoned, network failure), watch passes and completion requests are not kept. Not available during a watch, which highlights already.
- **Export (`Ctrl+S`) and copy (`F2`)** stay plain text, without highlighting.

### Before upgrading from 0.9.4

- **`Ctrl+D` no longer deletes the character after the cursor in the editor**: `Delete` does.

### Checks

- `go vet` and `go test -race ./...` pass on Linux; `go vet` passes and the binaries build for Windows and macOS.
- The whole interface against real clusters: Elasticsearch 7.17.29 and 9.5.4, OpenSearch 2.11.1 and 3.9.0 — run `_cluster/settings`, change a setting, run it again, `Ctrl+D`.
- Against a stand-in server: lines of `_cat` that move, a status that changes, an execution abandoned with `Esc`, an answer above 1 MiB, a watch, two connections, the 51st request.
- A review of the changes before this release found two defects, fixed: a compact JSON answer under 1 MiB that grew beyond it once indented was never compared, and a watch stopped before its first pass left the result highlighted.
- `govulncheck`: no known vulnerability.
- No security review. Nothing new is sent to the cluster, nothing new is written to disk.

### Known limits

- What is gone is counted, not shown.
- Only the previous run is compared: run the request in between, and the "before" is lost.
- `took` changes with every `_search` and is highlighted; arrays are compared by position, so an element inserted at the top highlights the ones after it.

## 0.9.4 (beta) — December 2026

**In one sentence**: `Ctrl+P` lists the requests already run on the cluster, to find one again and run it anew.

### What's new

- **Execution history (`Ctrl+P`)**: one line per execution, the most recent first — date, status, duration, request — with a preview. Type to filter, `Enter` takes you to the request in the editor, added back if it is no longer there; `Ctrl+E` runs it. It is kept from one session to the next, one file per cluster, for the last 1000 executions.
- **A record of what was sent**: a request is noted when it goes out, so a write abandoned with `Esc`, or cut short by a crash, is listed too. A request with variables shows the path actually sent: `DELETE logs-2025`, not only `DELETE ${index}`.
- **What isn't kept**: the responses, the values of variables in a body, and the body of requests that look like they carry a secret (security APIs, keys such as `password` or `api_key`) or exceed 16 KiB.
- **`history: false`** in `config.yaml` turns it off.

### Fixes

- **Closing the help (`F1`) or the recipes (`F8`) with `Esc`** gives the keyboard back to the result when they were opened from there, no longer to the editor.

### Before upgrading from 0.9.3

- **Requests are now kept on disk**, in `~/.config/termdevtools/history_<cluster>.jsonl`, readable by you alone. To avoid it, add `history: false` to `config.yaml` before the first launch. The setting is otherwise added to the file, at `true`.

### Checks

- `go vet` and `go test ./...` pass on Windows, Linux and macOS. On macOS, after the release: GitHub had no macOS machine available at release time, the tests passed there later, on the same code.
- The whole interface against real clusters: Elasticsearch 7.17.29 and 9.5.4, OpenSearch 2.11.1 and 3.9.0 — run requests, find them again after a restart, run one anew.
- No secret in the file: checked on its content, for the security APIs, the keys that evoke a secret and the variables of a body.
- A write abandoned with `Esc`, a truncated line, a read-only folder, `history: false`: checked against a stand-in server.
- A review of the changes before this release found no blocking defect.
- `govulncheck`: no known vulnerability.
- No security review. Nothing new is sent to the cluster.

### Known limits

- A secret under an unremarkable key, or in the path, isn't recognized: it is kept with the request.
- Some terminals keep `Ctrl+P` for themselves.

## 0.9.3 (beta) — December 2026

**In one sentence**: `Ctrl+R` runs the request under the cursor again every N seconds and highlights what changed.

### What's new

- **Watch mode (`Ctrl+R`)**: type the interval (5 seconds by default), `Enter`, and the request runs again until `Esc` or `Ctrl+R`. The values that differ from the previous run and the new lines are highlighted, what is gone is counted, and the scrolling stays where you left it. A line of `_cat` that only moved is not highlighted.
- **Made for production**: only requests that read can be watched, never two at once, and the watch pauses while another cluster is on screen (`Ctrl+O`). A run that fails leaves the last good result on screen; a refused account (401, 403) stops the watch.

### Before upgrading from 0.9.2

- **Nothing to do**: `Ctrl+R` did nothing before; the other shortcuts, the configuration and the saved files don't change.

### Checks

- `go vet` and `go test ./...` pass on Windows and Linux. **The tests did not run on macOS for this version**: GitHub had no macOS machine available. The macOS binary is built and `go vet` passes for it, nothing more.
- The whole interface against real clusters: Elasticsearch 7.17.29 and 9.5.4, OpenSearch 2.11.1 and 3.9.0 — an index created while `_cat/indices` is watched, a document indexed while its count is.
- The columns that identify a line of each `_cat` command checked against the answers of Elasticsearch 9.5.4 and OpenSearch 3.9.0.
- A cluster slower than the interval, a failed run, a refused account, two clusters open: checked against a stand-in server.
- A review of the changes before this release found, fixed with their tests: two replicas of one shard could be taken for each other; the interval was remembered per cluster instead of for the session; during a slow run, the status bar said that `Esc` abandons the request when it stops the watch.
- `govulncheck`: no known vulnerability.
- No security review. What is new towards the cluster is the request you chose to watch, sent again with the account of the connection, only if it reads.

### Known limits

- Reading doesn't mean cheap: a heavy search can be watched, choose its interval accordingly.
- A run is compared with the previous one only, not with the first. The elements of a JSON array are compared by position: one inserted at the top marks the following ones.
- An answer over 1 MiB is refreshed without highlighting.
- The highlighting is on screen only: the copy and the exports hold the plain result.
- Not checked on Elasticsearch 8.0.1 nor OpenSearch 2.0.1: their containers don't start on the machine used for the tests.

## 0.9.2 (beta) — December 2026

**In one sentence**: `Tab` completes the real names of the cluster's indices, aliases and data streams, then the endpoints of an index.

### What's new

- **`Tab` completes the cluster's own names**: `GET lo` then `Tab` offers the indices, aliases and data streams starting with `lo`, open or closed; after a comma too (`GET logs-a,lo`), and after an endpoint that takes a name last (`_cat/shards/lo`, `_cluster/health/lo`, `_data_stream/lo`...). The names are asked from the cluster each time, so none is outdated; hidden ones and those starting with `.` are offered only once you have typed the `.`.
- **`Tab` completes the endpoints of an index**: `GET logs/_se` offers `_search`, `_settings`..., also after a pattern, a list or a variable (`logs-*/`, `${index}/`). The list is built in, selected for the cluster's version.
- **`{index}` in your own `endpoints.txt`**: `{index}/_my_endpoint` is offered after a name, `_my/path/{index}` completes a name in its place.

### Fixes

- **The timer of a running request no longer stops** when a completion is made meanwhile.

### Before upgrading from 0.9.1

- **Nothing to do**: the shortcuts, the configuration and the saved files don't change. `Tab` on a name being typed, at the start of the path or after an endpoint that takes one (`_cat/shards/lo`), now sends a small `GET` to the cluster (`_resolve/index`); anywhere else, nothing more than before.
- An `endpoints.txt` written by `--export-defaults` with this version holds `{index}` lines that earlier versions would offer as they are.

### Checks

- `go vet` and `go test ./...` pass on Windows, Linux and macOS.
- Names asked from real clusters, through the whole interface: Elasticsearch 7.17.29 and 9.5.4, OpenSearch 2.11.1 and 3.9.0, with open, closed and hidden indices, an alias and a data stream; and an account limited to `logs-*` on a secured Elasticsearch 9.5.4, which is offered its own names only.
- The endpoints of an index probed on nine versions, from Elasticsearch 7.17.29 to 9.5.4 and from OpenSearch 2.11.1 to 3.9.0.
- A cluster that is slow, refuses or answers something else than JSON, text changed while waiting, several `Tab` in a row, a request in progress: checked against a stand-in server.
- A review of the changes before this release found, fixed with their tests: "no completion" still covered the timer of a running request; after `logs/`, a line of `endpoints.txt` about another index (`logs-app/...`) was offered.
- `govulncheck`: no known vulnerability.
- No security review. What is new towards the cluster is one read-only `GET`, sent only on `Tab`, with the account of the connection.

### Known limits

- Not completed yet: field names in a request's body, names inside a body, node, repository and snapshot names, indices of a remote cluster (`cluster:index`).
- At most 500 names are listed: beyond that, type more. Names outside ASCII are not offered.
- Upper and lower case count in a name, unlike in an endpoint.
- Not checked on Elasticsearch 8.0.1 nor OpenSearch 2.0.1: their containers don't start on the machine used for the tests.

## 0.9.1 (beta) — December 2026

**In one sentence**: `F12` opens the requests in your own editor, `Ctrl+U` deletes a line, and the binaries are built with Go 1.27.5.

### What's new

- **`F12` edits the requests in your own editor** (issue #15): the left panel's whole content opens in `$VISUAL`, else `$EDITOR`, else `vi` (`notepad` on Windows), with the interface suspended meanwhile; what you save comes back as one change that `Ctrl+Z` undoes. Vim and Neovim users get their real editor, configuration included. A graphical editor needs its wait option (`code -w`, `subl -w`).
- **`Ctrl+U` deletes the line under the cursor** (issue #16): it already worked, it is now in the help (`F1`) and the README, with `Ctrl+Z` and `Ctrl+Y` to undo and redo.

### Fixes

- **Go 1.27.5**: the binaries were built with Go 1.27.3, whose standard library has known vulnerabilities in `net/http` and `encoding/json` (GO-2026-7052, 7051, 7049, 7038, 6859). The dependencies are up to date as well.

### Before upgrading from 0.9.0

- **Nothing to do** with the binaries: the configuration and the saved files don't change.
- **`go install` now needs Go 1.26 or later** (Go 1.25 is no longer supported upstream, and a dependency requires 1.26).

### Checks

- `go vet` and `go test ./...` pass on Windows, Linux and macOS: among them, `Ctrl+U` and its undo through the whole interface, and `F12` with a stand-in editor (content changed and undone, editor failing, content unchanged, Windows line endings).
- A review of the changes before this release found, fixed with their tests where they can be: `Ctrl+C` typed while a graphical editor was open killed the program without saving; leaving the editor cleared the timer of a request still running; a Windows path with spaces in `$EDITOR` didn't work.
- `govulncheck`: no known vulnerability, neither in the dependencies nor in the standard library of Go 1.27.5, which the binaries are built with. It now also runs every day on GitHub, not only on a change.
- No security review: nothing changes in the connection, the authentication or what is sent to the cluster. The temporary file `F12` writes is readable by you alone and deleted when the editor closes.

### Known limits

- `F12` was tried with a stand-in editor only, not by hand with Vim, Neovim, VS Code or Notepad in a real terminal.
- `F12` has no alternative key: drop-down terminals such as Guake and Yakuake keep it for themselves.
- In `$EDITOR`, quotes are not parsed: a value is either a program as a whole or split on spaces.

## 0.9.0 (beta) — October 2026

**In one sentence**: the interface gets a look of its own — fixed colors, a header that says which cluster this is, colored methods — without losing a row on an 80×24 terminal.

### What's new

- **A new look**: fixed colors on a dark background of their own, the same whatever the terminal's theme; a terminal without 24-bit colors gets the closest ones it has. The panel with the focus has a thick blue border.
- **A header**: the first line gives the product, in a badge that tells Elasticsearch from OpenSearch, the URL and the user. On a protected cluster, the whole line takes the red or the yellow of the former banner, which no longer costs a line of the panels.
- **The status line and the shortcuts on one line**: the message on the left, as many shortcuts as it leaves room for on the right. It no longer shares the line with the URL and the user, and the panels keep their height. At 80 columns, fewer shortcuts show at once, the ones used most first; `F1` still lists them all.
- **Methods colored in the editor**: `GET` in teal, `POST` and `PUT` in blue, `DELETE` in red, comments dimmed.
- **A `▼` says there is more below**: on the bottom border of the editor, of the result and of the help screen, for as long as there is something left to scroll to.

### Before upgrading from 0.8.1

- **Nothing to do**: the shortcuts, the configuration and the saved files don't change. The cluster and the user have moved from the bottom line to the top one, and at 80 columns fewer shortcuts show at once.

### Checks

- `go vet` and `go test ./...` pass on Windows, Linux and macOS: among them, contrast and the fallback in 8, 16 and 256 colors, what the header gives up when it doesn't fit, the coloring against selection, wrapping and scrolling, and the `▼` when the text just fits, once wrapped and once scrolled to the end.
- Tried in a real terminal against an Elasticsearch 9.5.4 and an OpenSearch 3.9.0 actually running (lab instances, not production): the demo is recorded on them. The look was reviewed by hand in Windows Terminal.
- A review of the changes before this release found, fixed with their tests: on a very narrow panel, the coloring went past the editor, onto the result next to it; with the mouse on, a click on the header left no panel with the focus; a short URL could be dropped from the header although it fit; a message with a line break hid the shortcuts; a very long line was scanned for every row on every frame.
- Privacy: the header shows nothing the status bar didn't, nothing more is sent to the cluster, and neither the changes nor the binaries hold a local path or address.
- `govulncheck`: no known vulnerability, neither in the dependencies nor in the standard library of Go 1.27.3, which the binaries are built with.
- The reference data (recipes, endpoints, `_cat` columns) has not changed since 0.6. No independent external audit was carried out.

### Known limits

- The look is dark whatever the terminal's theme, and there is no other.
- Not tried by hand in a terminal without 24-bit colors, macOS Terminal among them: the closest colors are worked out by tcell, and only that they stay distinct is tested.
- In the editor, only methods and comments are colored: `TextArea` draws a single color, and the JSON of a body stays plain.
- The `▼` covers the editor, the result and the help screen, not the recipe catalog's lists.
- The limits of 0.8.0 still apply.

The look owes its inspiration, and its palette, to [Kibanaut](https://github.com/bertokhoury/Kibanaut).

## 0.8.1 (beta) — October 2026

**In one sentence**: the help screen gives TermDevTools' version and the cluster's, and `F2` and `F9` copy in any terminal on a Mac.

### What's new

- **The help screen (`F1`) gives the versions**: TermDevTools' own, and the connected cluster's (`Elasticsearch 9.5.4`, `OpenSearch 2.19.6`) when detected — the two things a bug report asks for first. The status bar keeps showing the cluster's in short form (`ES 9.5.4`).
- **`F2` and `F9` copy in any terminal on a Mac**: outside SSH, the copy goes through the system's pasteboard (`pbcopy`) rather than the terminal — macOS Terminal, which doesn't support the terminal's way, included. The status bar then confirms the copy without reservation. Through SSH, nothing changes: the terminal remains the only way to the clipboard of the machine you're at.

### Fixes

- **Which terminals copy with `F2` and `F9`**: the documentation counted GNOME Terminal among them; neither it nor the other VTE-based terminals, nor macOS Terminal, support the copy through the terminal (OSC 52). It now lists those that do, and the `tmux` setting it needs (`set -g set-clipboard on`).

### Before upgrading from 0.8.0

- **Nothing to do**: the shortcuts, the configuration and the saved files don't change.

### Checks

- `go vet` and `go test ./...` pass on Windows, Linux and macOS: among them, the versions on the help screen, drawn on a simulated 80×24 screen; `F2` and `F9` through a stand-in pasteboard, and their fallback on the terminal; on macOS, the real `pbcopy`, with accented text under a locale that isn't UTF-8.
- Not tried by hand: the copy in a real macOS Terminal session, nor the copy through the terminal (OSC 52) in Windows Terminal.
- `govulncheck`: no known vulnerability, neither in the dependencies nor in the standard library of Go 1.27.3, which the binaries are built with.
- No security review for this release: nothing changes in the connection, the authentication or what is sent to the cluster. The reference data (recipes, endpoints, `_cat` columns) has not changed since 0.6.

### Known limits

- Through SSH, from a terminal that doesn't support the copy through the terminal (macOS Terminal among them), `F2` and `F9` still copy nothing: `Ctrl+S` exports the result to a file.
- The limits of 0.8.0 still apply.

## 0.8.0 (beta) — October 2026

**In one sentence**: several clusters can stay open in one session — `Ctrl+O` switches between them, each found again as it was left.

### What's new

- **Several clusters in one session** (`Ctrl+O`, issue #10): the connection screen opens again in session. Each connection stays open with all its state — requests, cursor, result — until exit: a cluster already open, marked `open connection`, goes back to its screen as you left it, without connecting again; another one goes through the form, as at startup. `Esc` goes back to the cluster on screen.
- **Switching cancels nothing**: a request in progress, read or write, runs to completion; its answer lands in its cluster's panels, and the status bar on screen says it came.
- **Exiting saves every open connection** (`Ctrl+C`, "Quit", `SIGTERM`/`SIGHUP`), and switching saves the left panel on screen.

### Fixes

- **The confirmation of a write no longer lets the text behind it show through**: its margin, a column on either side, was never drawn, and the text of the editor or of the result showed in it. There since 0.7.3.

### Before upgrading from 0.7.5

- **Nothing to do**: startup, the other shortcuts and the help bar don't change. One connection per URL: to change the protection or the credentials of an open connection, quit and relaunch, as before.

### Checks

- `go vet` and `go test ./...` pass, run on Windows: unit tests and tests of the interface on a simulated 80×24 screen, switching between two local test servers (A → B → A, a request carrying on off screen, every connection saved on exit); the interface's tests pass on Linux too.
- Tried by a contributor against an OpenSearch 3.9.0 and an Elasticsearch 9.5.4 actually running (lab instances, not production), with targeted race-detector tests; the new demo is recorded against the same two versions.
- Memory, measured on Windows: a 60 MiB JSON response takes about 450 MiB once displayed; the next request on that connection gives it back.
- An independent security review of the switch found that a connection attempt left in progress could, once an open cluster was gone back to, take the screen over and open a second connection to that cluster, the keys then going to the one whose protection wasn't the one shown. Fixed before this release, with a test reproducing it.
- `govulncheck`: no known vulnerability, neither in the dependencies nor in the standard library of Go 1.27.3, which the binaries are built with.
- The reference data (recipes, endpoints, `_cat` columns) has not changed since 0.6. No independent external audit was carried out.

### Known limits

- One connection per URL: to change the protection or the credentials of an open connection, quit and relaunch.
- Each open connection keeps its last result in memory, several times its size once displayed; any request on that connection frees it.
- The notice of an answer received off screen fits on an 80-column line for a URL of up to about 35 characters; beyond that, its end is cut short.
- The limits of 0.7 still apply.

Thanks to @amineamanzou for the idea, the discussion that shaped it, and the tests (#10).

## 0.7.5 (beta) — October 2026

**In one sentence**: a request in progress can be abandoned with `Esc`, and the status bar counts the seconds of the wait.

### What's new

- **Abandon the request in progress**: `Esc` closes its connection, and the result panel keeps what it showed. For a write, the status bar warns that the cluster may have carried it out anyway.
- **Live timer**: from the first second on, the status bar counts the seconds of the wait — `request in progress... 12 s — Esc to abandon`.
- **A newer request cancels a read still in progress**, instead of letting it run until the timeout for an answer that would be ignored: a heavy search stops loading the cluster. A write is left to finish.

### Fixes

- **A "New connection" typed with the URL of a known cluster no longer loses the keys written by hand on its entry** (`secret_env`, `secret_file`, `proxy`, `distribution`, `version`): they are kept, and apply to that connection already — its proxy, its override. Known limitation of 0.7.4.

### Before upgrading from 0.7.4

- **Nothing to do**: with no request in progress, `Esc` does what it did before.

### Checks

- `go vet` and `go test ./...` pass, run on Windows: unit tests and tests of the interface on a simulated 80×24 screen, where a request is abandoned, superseded and timed against a local test server; the tests Windows skips pass on Linux.
- The status bar's messages fit on an 80-column line in English and French; the longest, a write abandoned, takes 70 columns.
- From this release on, every pull request is checked on GitHub: formatting, `go vet` and the unit tests, on Linux, Windows and macOS. The workflow has read-only rights and its actions are pinned to a commit.
- `govulncheck`: no known vulnerability, neither in the dependencies nor in the standard library of Go 1.27.3, which the binaries are built with.
- The reference data (recipes, endpoints, `_cat` columns) has not changed since 0.6.
- Abandoning was not tried against a real cluster. No independent external audit was carried out.

### Known limits

- Closing the connection doesn't undo what the cluster has already received: a write abandoned may have been carried out.
- The limits of 0.7 still apply.

## 0.7.4 (beta) — October 2026

**In one sentence**: a cluster's secret can be read from an environment variable or a file instead of being typed at every connection.

### What's new

- **Secret without retyping**: `secret_env: NAME` (an environment variable) or `secret_file: path` (a file, absolute path or `~/`), added by hand to a cluster's entry in `config.yaml`, say where its secret is — password, API key secret or `encoded` form, Bearer token, client key passphrase, whichever its authentication asks for. The form opens with the field filled in and the focus on "Connect": `Enter` is enough. The message area names the variable or the file.
- **Never blocking**: a variable unset or empty, a file missing, unreadable, empty or larger than 64 KiB, a relative path, both keys on one entry, or a file that isn't a regular UTF-8 text file (a pipe, a device, UTF-16 as `>` writes it in Windows PowerShell 5.1) — the field stays empty, the message says why, and the secret is typed as before. Nothing is sent before "Connect".
- **The program still writes no secret**: `config.yaml` holds where the secret is, never what it is, and `F9` keeps its placeholders. The file is yours to protect: on Linux and macOS, one that other users can read is used all the same, with a warning (`chmod 600`).

### Fixes

- **Connection form on 80 columns**: a new connection's URL, the paths of the client certificate, its key and the CA, and in French the passphrase, ran over the form's frame; these fields are now narrowed to fit inside it, their content scrolling.
- **Secret field after switching authentication**: switching to another authentication type and back left the field looking empty while the secret typed was still sent; the field now shows what it holds.
- **Panel switch under PuTTY** (#8): the help (`F1`) and the documentation said `Alt+←/→` switches panels on macOS only; it does on every system, and is the way to do it where `Ctrl+←/→` doesn't get through, as under PuTTY. The help's PuTTY advice now names it.

### Before upgrading from 0.7.3

- **Nothing to do**: a `config.yaml` without `secret_env` or `secret_file` behaves as before — the secret is asked for at every connection.

### Checks

- `go vet` and `go test ./...` pass, run on Windows: unit tests and tests of the interface on a simulated 80×24 screen; the secret tests also pass on Linux, where the warning about a file other users can read and the refusal of a device are checked.
- Basic Auth, API key and Bearer token connect against a real Elasticsearch 9.5.4 with security on, each with its secret read from a variable and from a file, through the connection form. The real-cluster tests of authentication and of the protection (Elasticsearch 9.5.4, OpenSearch 3.9.0) still pass.
- A security review of the secrets came before the release: no leak of the secret, nothing sent before "Connect". The two points it raised — a pipe or a terminal named by `secret_file` froze the interface, a UTF-16 file sent a garbled secret — are fixed and covered by tests.
- Visual review of the form's messages, in English and French, at 80×24.
- `govulncheck`: no known vulnerability, neither in the dependencies nor in the standard library of Go 1.27.3, which the binaries are built with.
- The reference data (recipes, endpoints, `_cat` columns) has not changed since 0.6.
- No independent external audit was carried out.

### Known limits

- The secret is read when the form opens; `F9` doesn't refer to the variable or the file (it keeps its placeholder). No OS keychain.
- A "New connection" typed with the URL of a known cluster replaces its entry: the keys written by hand (`secret_env`, `secret_file`, `proxy`, `distribution`, `version`) are lost. Picking the cluster from the list keeps them.
- The limits of 0.7 still apply.

## 0.7.3 (beta) — October 2026

**In one sentence**: a production cluster can be protected — the requests that write are confirmed or refused, and a banner says so.

### What's new

- **Per-cluster protection**, chosen in the connection form, right under the URL, and saved in `config.yaml` (`protection:`):
  - "writes need confirmation" (`confirm`): a request that writes opens a popup naming the cluster and the request, with the focus on "Cancel" — `Enter` pressed out of habit or `Esc` sends nothing. "Send" sends the request as it was resolved on `Ctrl+E`.
  - "read-only" (`read_only`): a request that writes is refused, nothing is sent, and the status bar says how to allow it.
  - "none" (`none`), the default: nothing changes for existing clusters.
- **What writes**: any `PUT`, any `DELETE`, and any `POST` missing from a list of known reads (`_search`, `_count`, `_msearch`, `_mget`, `_field_caps`, `_analyze`, `_explain`, pipeline simulations…) — `_bulk` and `_delete_by_query`, but also `_refresh`, `_flush` or `_forcemerge`, which act on the cluster. The request is classified after `${name}` variables are substituted. `GET` requests go through, except `_refresh`, `_flush` and OpenSearch's SQL or PPL; `F9`, completion and recipes aren't affected. The path classified is the one actually sent (without what follows a `#`), and a path with a `.` or `..` segment is always a write.
- **Banner** across the top of a protected cluster's main screen: red with confirmation, yellow with read-only, with an optional label ("PROD · read-only"). It follows the interface language (`F3`). A cluster without protection keeps exactly the layout of earlier versions.
- **Cluster history**: the protection shows under the URL of each protected cluster (`auth: basic · PROD · writes need confirmation`).
- **Unknown value** in `config.yaml` (a typo such as `protection: readonly`): read-only applies, the most restrictive level, and the form says so.

The level is set at connection: to change it, connect again. It is a safety net against slips, not security — anyone who can run the tool can remove it. To really prevent writing, use an account with no write privilege on the cluster.

### Fixes

- **The status bar's message is no longer cut from its first word on an 80-column terminal**: a realistic URL and user name left it a few columns. It now comes first — the user gives way, then the URL is cut short, then the cluster — and is only cut short, with a `…`, when it doesn't fit alone.

### Security

- **Binaries built with Go 1.27.3**, the latest Go release; `go.mod` now asks for that version.

### Before upgrading from 0.7.2

- **Nothing to do**: a `config.yaml` without `protection:` loads as before, with no protection and no banner, and a connection without protection writes no `protection:` key.
- **Status bar**: on a narrow terminal, the user name, then the URL, give way to the message when room is short.

### Checks

- `go vet` and `go test ./...` pass, run on Windows: unit tests, among them one case per pattern of the list of reads, and tests of the interface on a simulated 80×24 screen.
- The protection is checked against a real Elasticsearch 9.5.4 and OpenSearch 3.9.0: deleting an index is refused in read-only, where a search goes through; it doesn't happen while the confirmation is cancelled, happens once confirmed, and at once without protection. Both clusters do carry out `GET _refresh` and `GET _flush`, classified as writes.
- A security review of the protection came before the release; the bypasses it found (a `#` in the path, `..` segments, `GET _refresh`) are fixed and covered by tests.
- Visual review of the protection's screens, at 80×24.
- `govulncheck`: no known vulnerability, neither in the dependencies nor in the standard library of Go 1.27.3.
- The reference data (recipes, endpoints, `_cat` columns) has not changed since 0.6.
- No independent external audit was carried out.

### Known limits

- The list of reads can't be extended: a read missing from it is confirmed, or refused in read-only, for nothing. Only Elasticsearch 9.5 and OpenSearch 3.9 were used for the protection's real-cluster checks.
- The limits of 0.7 still apply.

## 0.7.2 (beta) — October 2026

**In one sentence**: TermDevTools installs with `go install`, and completion keeps the query after the cursor and accepts a leading `/`.

### What's new

- **`go install github.com/gnocent/termdevtools@latest`**: the module now has the repository's path, and versions are tagged with three numbers (`v0.7.2`), the form Go recognizes. The binary goes to `GOBIN`, or `$(go env GOPATH)/bin` when it is unset. Prebuilt binaries remain the recommended way.
- **`--version` without a stamped version**: a binary installed with `go install` gives the version installed, and one built with a plain `go build` in a clone gives the version Go derives from git (`v0.7.3-0.<date>-<commit>`, with `+dirty` if files were modified) instead of `dev`. `go run` still says `dev`.

### Completion

- **Query after the cursor**: completing `_cat/ind` in `GET _cat/ind?format=json` gives `_cat/indices?v&format=json` — the candidate's default parameters and your query under a single `?` — instead of a second `?`. Your query is kept as typed, and a key you set replaces the default with the same key.
- **Leading `/`**: `GET /_cat/pl` completed nothing; it now gives `GET /_cat/plugins?v`, keeping the `/`. A `/_cat/...` entry in an `endpoints.txt` is also recognized as a `_cat` command, so its columns complete too.
- **A type-ahead search that matches nothing**: `Enter` no longer inserts the entry left selected by an earlier search; it does nothing until the search is corrected (`Backspace`), cancelled (`Esc`) or replaced by an explicit choice — arrows, `Tab`, `PgUp`/`PgDn`, `Home`/`End`, or a click on an entry.

### Development

- `tools/testclusters.sh` runs with the `/bin/bash` 3.2 of macOS, and a test rejects the Bash 4 constructs that broke it.

Thanks to @efd6 for the request (#1) and to @amineamanzou for the changes (#3, #4, #6).

## 0.7.1 (beta) — October 2026

### Fixes

- **An incomplete request line no longer runs the request above it**: `Ctrl+E` on a line such as `GET` still being typed sent the closest request above, a `DELETE` for instance. Nothing is sent now, and the status bar says no request was found. A blank or comment line between two requests still runs the one above.
- **A new connection no longer fails on Linux because of the certificate directories**: `default_ca_dir` and `default_client_cert_dir` filled the certificate fields of a new connection with a directory, which was then loaded as a file — even in http, where those fields are hidden. They now only set where the certificate picker starts.
- **TLS files are only read when they are used**: the CA file only for https with verification on, the client certificate only for https. A path saved for a cluster in http, or with verification off, no longer blocks the connection. The command of `F9` follows the same rule.
- **Two exports in the same second no longer overwrite each other**: the file name now ends with a random number (`YYYYMMDD-HHMMSS-<number>.json`).
- **`F7` while the `_cat` columns are being fetched**: an answer from before the reload no longer replaces the new columns.

Thanks to @fbaligand for the report (#2) and to @amineamanzou for the fixes (#5, #7).

## 0.7 (beta) — October 2026

**In one sentence**: TermDevTools reaches a cluster through a proxy, takes API keys the way Kibana gives them as well as Bearer tokens, and no longer writes anything next to its binary.

**Why "beta"**: like 0.6, this version has only been used by its author so far. Going through a proxy was checked with test proxies, not with a real corporate proxy. Feedback is welcome.

### What's new

- **HTTP and SOCKS5 proxies**: a cluster is reached through the proxy the `HTTPS_PROXY` / `HTTP_PROXY` environment variables designate, unless `NO_PROXY` excludes it. For one cluster in particular, `proxy:` on its entry in `config.yaml` takes precedence: a proxy URL (`http://…`, or `socks5://…` — what `ssh -D` opens), or `none` for a direct connection. `F9` writes it into the curl command when `config.yaml` sets it.
- **API key in its `encoded` form**: the key as Kibana shows it when created is pasted straight into the secret field, with no identifier. The identifier is taken from the key and saved. Entering the identifier and the secret works as before.
- **Bearer token**: a new authentication type, for a service account token, an access token or a JWT. Like any secret, it is asked again on every connection and never saved.
- **Exports go to your configuration directory**: `Ctrl+S` on the result writes to `~/.config/termdevtools/exports/`, no longer next to the binary. Exporting therefore also works in a shared or read-only installation, and each user has their own. The status bar still shows the path of the file written.
- **The crash report** (`crash-<date>.log`) is written to the same place: the program no longer writes anything to its binary's directory.
- **Messages of the connection screen on three lines**: a long error is no longer cut after the first.

### Security

- **A proxy is never used without being shown**: while connecting, at the head of the message if the connection fails, and in the status bar once connected. Its credentials, for their part, are never displayed nor copied, and are sent to it alone.
- **A proxy reached over TLS (`https://proxy…`) is refused**: the cluster's TLS settings — its client certificate, a verification turned off — would apply to the proxy as well.
- **Nothing secret in `config.yaml`**, as before: credentials in `proxy:` are refused, and a Bearer token is never saved.
- **An API key secret with no identifier is refused before anything is sent**, with a message saying what to enter.
- **Binaries built with Go 1.27.2.** That version of Go fixes flaws of its standard library published since 0.6, two of which concern a client like this one: the desynchronization of an HTTP/1 connection after a proxy rejects a `CONNECT` tunnel (GO-2026-6605) and the bypass of a memory limit when parsing headers (GO-2026-6608). `go.mod` now asks for that version.

### Before upgrading from 0.6

- **Proxy**: 0.6 ignored `HTTPS_PROXY` and `HTTP_PROXY`. If either is set on your machine, a cluster reached directly so far will go through that proxy. If it must not, add it to `NO_PROXY`, or set `proxy: none` on its entry in `config.yaml`. On failure, the message starts with the proxy gone through and recalls both remedies.
- **Exports**: an `exports/` directory left next to the binary is neither moved nor deleted; take your files from it if you need them.
- **API keys**: nothing to do. Existing entries keep their identifier; only the label of the secret field changes.

### Checks

- Password, API key (in both forms) and Bearer token: checked against a real Elasticsearch 9.5.4 with security on — accepted with the right secret, turned down with a wrong one.
- Proxy: checked with a test HTTP proxy and a test SOCKS5 server — a tunnel to a cluster in https with its certificate verified end to end, each side's credentials kept to itself.
- `govulncheck`: no known vulnerability, neither in the dependencies nor in the standard library of Go 1.27.2. With Go 1.27.1, it reported eight in the standard library.
- The reference data (recipes, endpoints, `_cat` columns) has not changed since 0.6: its checks against eleven real clusters are those of 0.6 and were not run again.
- No independent external audit was carried out.

### Known limits

- OpenSearch managed by AWS with IAM authentication (SigV4) is not supported.
- Proxy: its credentials are only given through the environment variable, with Basic authentication; NTLM, Kerberos, PAC files and Windows' proxy settings are not supported. No real corporate proxy was tried.
- Bearer token: only an Elasticsearch service account token was tried; Elasticsearch and OpenSearch JWTs were not. The program doesn't renew an expired token.
- The demo animation of the README was recorded with 0.5: it shows neither the recipe catalog nor these additions.

## 0.6 (beta) — October 2026

**In one sentence**: TermDevTools now needs nothing but its binary, recognizes Elasticsearch and OpenSearch and their version, and offers a catalog of ready-made requests suited to the cluster.

**Why "beta"**: the recipe catalog, OpenSearch support and the selection by version are new. They were checked against eleven real clusters (see below), but not yet by users other than their author. Feedback is welcome.

### What's new

- **Recipe catalog (`F8`)**: about a hundred ready-made requests, filed by theme — overview, shards and allocation, nodes and resources, indices, tasks, snapshots, index lifecycle, upgrade and maintenance, search. Filter by typing, preview, `Enter` inserts the recipe at the end of the editor, cursor on its request. Recipes are written in English.
- **Elasticsearch and OpenSearch, by version**: the distribution and version of the cluster are detected at connection and shown in the status bar (`ES 9.5.4`, `OS 2.19.6`). Only the recipes and endpoints that exist on that cluster are offered. Coverage: Elasticsearch 7.17 to 9.x, self-managed OpenSearch 2.x and 3.x.
- **No file to install next to the binary anymore**: recipes, endpoints and `_cat` columns are built in. Releases are plain binaries, with their SHA-256 checksums.
- **Your own recipes and endpoints**: plain text files in `~/.config/termdevtools/` (or next to the binary, to share them), added to the built-in ones without replacing them. `F7` reloads them; a mistake in a file is reported with the file and the line.
- **`_cat` columns asked from the cluster**: completion of the `h=` and `s=` parameters queries the cluster itself, so it is exact whatever its version.
- **Client keys encrypted in the PKCS#8 format** (mTLS): the format OpenSSL writes by default is now read, in addition to the older encrypted PEM format.
- **`termdevtools --version`** and **`termdevtools --export-defaults <directory>`** (writes the built-in recipes and endpoints out as files, to read them or start from them).

### Security and reliability

- **HTTP redirections are no longer followed.** A redirection is displayed as it is. Previously, a `302` answer silently turned a `DELETE` or a `POST` into a `GET` of the new address.
- **A URL carrying credentials is refused** (`https://user:password@host`): the URL is saved in `config.yaml`, where the password would have ended up.
- **`Ctrl+C` always saves before quitting**, including when the help, the search bar or a list is open. If the save fails, the program says so and waits for a second `Ctrl+C`.
- **Atomic saves**: a full disk or an interruption during a write no longer destroys the previous content (requests, `config.yaml`).
- **`config.yaml` keeps its comments** after every connection, as well as the keys this version doesn't know and a default directory deliberately left empty.
- **A response larger than 64 MB is no longer loaded**: the request is reported as failed, with the advice to narrow it down.
- **Fixes**: crash of the search in the result after a shorter result; a slow connection given up on can no longer replace the session opened since; only the answer to the last request sent is displayed; with the mouse enabled, the focus follows clicks.

### Before upgrading from 0.5

- **Companion files**: `cat_columns.txt` is no longer read and can be deleted. `endpoints.txt`, if left next to the binary, is read as an *addition* to the built-in list: delete it unless you had added endpoints of your own to it. `cheatsheet.txt` keeps its role; delete it to get the built-in starting content.
- **Starting content of the editor**: a few universal requests instead of a long cheatsheet, whose content is now in the catalog (`F8`). Requests you already saved don't change.
- **An `http://` address that redirected to `https://`**: the connection now fails, naming the new address; correct the URL.
- **Credentials in the URL**: such an entry in `config.yaml` is refused at connection; remove them from the URL and choose Basic Auth.
- **`F7`** now reloads all your files (variables, recipes, endpoints), not only the variables.
- **Interface in English by default**: the program starts in English as long as no language was chosen; `F3` switches to French and remembers that choice. This also applies to an existing installation where `F3` was never used (0.5 didn't durably record the language until it had been changed): press `F3` once. A language already chosen with `F3` is kept.
- **Generated files are in English**: the comments of a new `config.yaml` and of a new variables file are in English. Existing files are not rewritten.

### Checks

- Detection, endpoints, `_cat` columns and **every request of every recipe** run against eleven real clusters: Elasticsearch 7.17.29, 8.0.1, 8.11.4, 8.19.22, 9.0.8, 9.5.4; OpenSearch 2.0.1, 2.11.1, 2.19.6, 3.0.0, 3.9.0.
- PKCS#8 keys: checked against keys written by OpenSSL and through a full mTLS connection.
- `govulncheck`: no known vulnerability in the dependencies.

### Known limits

- OpenSearch managed by AWS with IAM authentication (SigV4) is not supported.
- No HTTP(S) proxy: `HTTPS_PROXY` is not honored.
- API keys are entered as identifier + secret, not in their `encoded` form.
- Exports (`Ctrl+S` on the result) are written next to the binary: in a shared or read-only installation, exporting fails.
- The demo animation of the README was recorded with 0.5: it doesn't show the recipe catalog.

## 0.5 — 24 August 2026

- Reusable `${name}` variables, per cluster, reloaded with `F7`.
- Line numbers in the editor, automatic closing of braces, brackets and quotes.
- File picker for the certificates of the connection screen.

## 0.4 — 14 August 2026

- `F10` as an alternative to `Tab` for completion, on terminals that intercept `Tab`.
- Mouse off by default.
- Crash report written to a file.
- Improved completion, reminder of the request at the top of the result.
- Fixed an offset in search, completion and request targeting after accented characters.

## 0.3 — 13 August 2026

- Install scripts (`install.sh`, `install.ps1`).
- On macOS, `Option`/`Alt` accepted in place of `Ctrl` for three shortcuts.

## 0.2 — 13 August 2026

- Interface in French or English, `F3` to switch language.

## 0.1 — 12 August 2026

- First published version: request editor, execution of the request under the cursor, formatted JSON result.
