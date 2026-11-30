# Pascal

A terminal-first AI coding assistant. Pascal is a personal fork of
[Crush](https://github.com/charmbracelet/crush) by Charm, used under its license
(see LICENSE.md). It is not affiliated with Charm.

## Build

Requires Go. On Termux: `pkg install golang git ripgrep`.

    git clone https://github.com/Ahmed9ali/Pascal.git
    cd Pascal
    ./build.sh
    cp pascal ~/.local/bin/    # or ~/bin on Termux

`./build.sh` stamps the version. Plain `go build` works but reports `devel`.

## API key

Run `pascal`, press `ctrl+l`, pick a model and paste the key. Or put it in
`~/.config/pascal/env` as `NAME=key` (for example `GEMINI_API_KEY=...`) and run
`chmod 600` on the file. Pascal refuses an env file other users can read.

## Safety defaults

- Writes, shell commands and reads outside the project ask for permission first.
- Yolo and sysadmin modes (`-y`, `-yy`) are refused unless `PASCAL_ALLOW_YOLO=1`
  is set for that command.
- Telemetry and provider-list updates are off. Opt in with
  `PASCAL_ENABLE_METRICS=1` and `PASCAL_ENABLE_PROVIDER_UPDATE=1`.
- Update checks are disabled.

## Files

- Config: `~/.config/pascal/` (run `pascal dirs` to see paths)
- Data and sessions: `~/.local/share/pascal/`
- Project context: `PASCAL.md` or `AGENTS.md` in the project folder

## Develop

    go test -skip 'TestCoderAgent|TestRunStopsOnTerminationSignal|TestRespawnKeepsPreviousServerOutput' ./...

`TestCoderAgent` replays recordings made against a hosted service and is skipped.
