# speedtest

A small web app that measures the internet speed of the machine it runs on, and
shows that machine's live system metrics. Press one button in the browser and
watch the result in every open tab.

Go backend, React frontend.

## Features

- Download, upload, ping and jitter, with the live speed while the test runs
- Test server chosen automatically: the lowest ping among the quickest five
- All open tabs share one test and see the same updates
- CPU, memory, disk, network and uptime, collected only while a tab is open
- Reset button to clear the last result
- Docker image built from `scratch`, about 12 MB

> The speed measured is that of the **server machine**, not of the phone or
> laptop you open the page on.

## Run with Docker (Linux)

```sh
docker compose up -d --build
```

Open <http://127.0.0.1:8080>.

`compose.yaml` uses the host network, so the network meters show real traffic.
It limits the container to 128 MB of memory and 1 CPU. A much faster connection
may need more CPU, or the test reads lower than the real speed.

## Run from source

Needs Go 1.27.4 or newer and [Bun](https://bun.sh).

```sh
cd web && bun install && bun run build && cd ..
go run .
```

Use another address with `go run . -addr 127.0.0.1:9000`.

For UI development with hot reload, use two terminals:

```sh
go run .                 # API on :8080
cd web && bun run dev    # UI, forwards /api to the Go server
```

## Open it on other devices with Tailscale

```sh
tailscale serve --bg 8080
tailscale serve status   # shows the HTTPS address
```

The app has **no login**. It listens on `127.0.0.1` by default; do not expose it
to the public internet, or anyone can run tests and use your bandwidth.

## How it works

```
speedtest ──┐
            ├──► hub (state + watch channel) ──► /api/events ──► every tab
monitor   ──┘
```

| Path | Purpose |
|---|---|
| `main.go` | reads the flags and starts the server |
| `server.go` | HTTP routes (Echo v5) |
| `hub/` | shared state, starting a test, starting and stopping the monitor |
| `gox/speeds.go` | the speed test |
| `gox/system.go` | system metrics |
| `units/` | unit conversions |
| `web/` | React, Vite and Tailwind CSS v4 |

## API

| Route | Description |
|---|---|
| `POST /api/speedtest` | starts a test, or joins the running one |
| `POST /api/reset` | clears the last result (`409` while a test runs) |
| `GET /api/events` | Server-Sent Events stream of the current state |

A test that has started runs to the end, even if every tab is closed.

## Built with

[speedtest-go](https://github.com/showwin/speedtest-go),
[Echo](https://echo.labstack.com),
[gochan](https://github.com/amorey/gochan),
[gopsutil](https://github.com/shirou/gopsutil)
