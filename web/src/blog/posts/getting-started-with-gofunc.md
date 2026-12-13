---
title: Getting Started with gofunc: Your First Go Execution Trace
description: A step by step onboarding guide. Capture a Go execution trace, read the goroutine timeline, the G-M-P scheduler view and pprof flame graphs, then run your own code in the browser lab.
image: /blog/getting-started/timeline.webp
imageAlt: The gofunc goroutine timeline for the Worker Pool lab, with wait reasons on every interval
tags: Getting started, Go execution trace, Go concurrency, pprof, Tutorial
date: 2026-12-13
published: true
---

gofunc is a free, open source Go runtime lab. You capture a Go program from the command line, then follow its goroutines, heap and sampled call stacks in the browser or the terminal. This guide takes you from zero to reading your first execution trace, then shows how to run your own code.

You need a Mac or a Linux machine. Go must be installed to compile workloads.

## 1. Open the lab

Start at [gofunc.xyz/lab](https://gofunc.xyz/lab). The browser lab opens execution traces (`.trace`, `.out`) and pprof profiles (`.pprof`, `.prof`) without uploading them: the file is parsed in your browser by a WebAssembly build of the Go trace parser.

![The gofunc lab home page with Start an experiment and Import a capture](/blog/getting-started/lab-home.webp)

You can read existing captures right away. To run Go code, you need the CLI.

## 2. Install the CLI

Pick one:

```sh
brew install atharvamhaske/tap/gofunc
```

```sh
go install github.com/atharvamhaske/gofunc/cmd/gofunc@latest
```

```sh
curl -fsSL https://raw.githubusercontent.com/atharvamhaske/gofunc/main/install.sh | sh
```

The install script needs no sudo. It checks the download against the release's `SHA256SUMS` and installs into `~/.local`. Check it worked with `gofunc version`.

## 3. Capture your first trace

The quickest start is the terminal lab:

```sh
gofunc tui
```

Press Enter to run Worker Pool, then use the arrow keys to move between goroutines and intervals. To save a capture and open it later in the browser, run a lab with trace mode:

```sh
gofunc lab worker-pool -mode trace > worker-pool.gofunc.json
```

Worker Pool sends eight jobs through a pool of three workers. It is small enough to read in one screen and shows the patterns you will meet in real services: goroutines waiting on channels, sleeping, and being woken.

## 4. Read the goroutine timeline

Back in the lab, choose **Import a capture** and select the JSON report. The **Timeline** shows one row per goroutine. Each colored interval is a state: running, runnable, syscall or waiting, and waits are colored by their reason, such as a channel receive or a sleep.

![The goroutine timeline with channel receive, sleep and select waits](/blog/getting-started/timeline.webp)

Select an interval to see how long the goroutine stayed in that state and the stack frames the trace recorded. This is the question gofunc is built to answer: not only that a goroutine waited, but on what, and where in your code.

## 5. See the scheduler with G-M-P

Open **G-M-P** to see the same run from the scheduler's side. Each row is a processor (a P), and the bars show which goroutine ran on it and when. With `GOMAXPROCS` set to 2 you can watch three workers share two processors.

![The G-M-P view with goroutines placed on processor rows](/blog/getting-started/scheduler.webp)

Try changing **P** in the toolbar and running again. Comparing runs with one and four processors is one of the fastest ways to build intuition for the Go scheduler.

## 6. Find hot code in pprof flame graphs

Run the same lab in profile mode to capture CPU and memory profiles:

```sh
gofunc lab worker-pool -mode profile > worker-pool-profile.gofunc.json
```

Import it and open **Profiles**. The flame graph width shows sample weight, not elapsed time. Click a frame to inspect it, double click to zoom in, and use the function list to see flat and cumulative weight.

![A pprof allocation flame graph in the gofunc Profiles view](/blog/getting-started/profiles.webp)

## 7. Run your own code in the browser

To compile and run code from the website, pair it with a runner on your machine:

```sh
gofunc serve -allow-origin https://gofunc.xyz
```

The runner listens only on `127.0.0.1` and prints a session token. In a terminal it shows a small card: press `c` to copy the token, `r` to reveal it, `o` to open the lab and `q` to stop. Then open **Runner settings → My computer** in the lab and paste the token.

![The Connect a runner dialog with the command to start the runner](/blog/getting-started/runner-settings.webp)

The browser talks straight to `127.0.0.1` with that token. Nothing goes through gofunc's servers, and stopping the runner revokes the token. Only pair a site you trust, because it can then run code with your user permissions.

Now **Start an experiment**, edit the code and press **Run experiment**, or open any of the 46 labs, predict the outcome, and check your answer against the trace.

## 8. Go further with your own services

- Trace your own project: `gofunc trace -dir /path/to/repo -- go test .`
- Capture a service that already imports `net/http/pprof`, without restarting it: `gofunc attach localhost:6060` records a 5 second trace, a CPU profile, and goroutine and heap snapshots.
- Compare two runs: `gofunc diff before.json after.json`
- Let your AI assistant use it: `gofunc mcp` starts an MCP server for Claude Code, Cursor and other assistants. See the [MCP guide](/mcp).

## Where to go next

- [Learn Go concurrency](/lab/learn): 46 predict-first labs, from goroutines and channels to deadlocks and goroutine leaks
- [Worker Pool](/labs/worker-pool), [Deadlock](/labs/deadlock) and [Goroutine Leak](/labs/goroutine-leak) are good first labs
- [gofunc vs go tool trace](/vs/go-tool-trace) explains when to use each tool

gofunc is MIT licensed and open source on [GitHub](https://github.com/atharvamhaske/gofunc). Issues and pull requests are welcome.
