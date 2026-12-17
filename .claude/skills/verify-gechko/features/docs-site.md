# Documentation site

The Hugo site in `docs/` is published to https://go-ech.github.io/gechko/ by `.github/workflows/docs.yml`. Users read the Getting started and guides there.

## Sub-features

- `docs-build`: the site builds without warnings.
- `docs-pages`: home, Getting started, the three guides, and FAQ are reachable from the sidebar.

## How to get to it (user POV)

- Open https://go-ech.github.io/gechko/ (after the docs workflow ran on main), or build locally.

## Driving it with drive.sh

`drive.sh` does not cover the site. Use these commands from the repository root.

Preconditions: `docs/hugo.toml` exists on this branch.

- **Build.** Run `go run github.com/gohugoio/hugo@v0.172.3 --source docs --destination "$RUN_DIR/site/gechko"`. Expect exit `0`.
- **Serve.** Pick a free port: `port=$(python3 -c 'import socket;s=socket.socket();s.bind(("127.0.0.1",0));print(s.getsockname()[1])')`.
  Run `python3 -I -m http.server "$port" --bind 127.0.0.1 -d "$RUN_DIR/site" &` and record its pid in `$RUN_DIR/site.pid`.
- **Screenshot.** Run `"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" --headless=new --hide-scrollbars --window-size=1280,1100 --screenshot="$EVIDENCE_DIR/docs-home.png" "http://127.0.0.1:$port/gechko/"`.
  Expect the banner, the description line, and a sidebar ordered Home, Getting started, Guides (three pages), FAQ.
- **Stop.** Kill the pid in `$RUN_DIR/site.pid` before `cleanup.sh`.

## Gotchas

- Always pick a free port: a fixed port can already be used by another process on the machine.
- Pages paths start with `/gechko/`: opening the built files with `file://` breaks the links.
