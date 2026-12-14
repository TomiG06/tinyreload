<p align="center">   <img src="assets/gopher.png" width="160" alt="Go Gopher mascot"> </p>

<h1 align="center">tinyreload</h1>

<p align="center">   A tiny live-reload server for static sites, written in Go.   <br>   One small binary. No tooling. No configuration. </p>


## Overview

`tinyreload` is a lightweight development server for static sites that automatically reloads your browser when files change.

It supports CSS hot-reloading without a full page refresh, while other file changes trigger a regular browser reload.

## Setup

Clone the repository and run the setup script:

```bash
./setup.sh
```

## Usage

Start the server:

```bash
tinyreload -path path/to/static -addr :9090
```

Then open [http://localhost:9090](http://localhost:9090).

## How it works

- Serves static files from the specified `-path` directory.
- Automatically injects `<script src="/tinyreload.js"></script>` into HTML files.
- Watches the directory recursively for filesystem changes.
- Notifies connected browsers of file changes over WebSocket.
- **CSS files:** Reloaded without refreshing the page.
- **Other files:** Trigger a full page reload.

## Features

- **CSS hot-reloading** – Updates stylesheets without a page refresh.
- **Embedded assets** – JavaScript is bundled into the binary; no external runtime files required.
- **Smart reloading** – Selects between CSS hot-reloading and full page reloads.
- **Directory redirects** – Resolves directory requests to their `index.html`.
- **No-cache headers** – Prevents browsers from serving stale HTML.
- **Recursive watching** – Monitors subdirectories while ignoring dotfiles.

## Configuration

| Flag    | Default | Description          |
| ------- | ------- | -------------------- |
| `-path` | `./`    | Directory to serve   |
| `-addr` | `:9090` | Address to listen on |

## Known limitations

- Some editor-generated files, particularly internal Vim files, may trigger unnecessary reloads. Ignore patterns are not configurable yet.

## Planned features

- JavaScript module HMR.
- Configurable file ignore patterns.

## Credits

The Go Gopher was originally designed by Renée French.

The mascot illustration used in this README is AI-generated and based on the Go Gopher character.

The original Go Gopher artwork is licensed under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).

