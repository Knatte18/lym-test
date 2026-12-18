# Brokered `git commit` timing, step by step

Status: open

## Question

Inside the agent sandbox, `git` is lym's git shim, which forwards `git commit` over a Unix socket to a host broker.
The broker places the call, starts the sandbox launcher on the host and runs the commit there.
This study times one whole `git commit -m` of one changed file, step by step,
so the next cut in the shim targets the largest remaining step.

## Setup

- Installed lym; the shim script execs `lym gitshim`; host git 2.53.0.
- Input: `docs/research/gitshim-commit-timing-input.txt`, one changed line per commit, staged before the timed call.
- Run from the writer's own pane, inside its sandbox, in this worktree, on 2026-12-18 between 07:43 and 07:46 local time.
- Three warm-up commits, not counted, then 10 counted commits (`Timing input: repeat 1` to `repeat 10`); all stay on the branch.
- No model calls are part of the measurement.
- The machine was under other load: the one-minute load average read 12.1 to 15.1 on 12 cores after each of repeats 5 to 10.
  No reading was taken for repeats 1 to 4.

## Method

Each counted commit ran under `strace --seccomp-bpf -f -ttt` tracing `execve`, `exit_group`, `connect`, `read` and `write`.
The trace's timestamps cut the commit into contiguous segments that add up to the whole:

| Segment | From | To |
|---|---|---|
| Shim script | `execve` of the shim script | `execve` of `lym` |
| lym start | `execve` of `lym` | `execve` of `git --version` |
| Version check | `execve` of `git --version` | `execve` of `git config --list` |
| Config listing | `execve` of `git config --list` | `execve` of `git rev-parse` |
| rev-parse and hub config reads | `execve` of `git rev-parse` | `execve` of `git config --get core.hooksPath` |
| Commit-hook lookup | `execve` of `git config --get core.hooksPath` | `connect` to the broker socket |
| Broker socket wait | `connect` | `read` of the broker's reply |
| Shim tail | reply `read` | exit of the shim process |

The rev-parse segment also holds the shim's reads of the hub's `shuttle.yaml`, `agents.yaml` and `claude.yaml`.
The shim tail holds the write of git's output and a scan of the shim's trace-log directory.

The in-sandbox segments carry tracing overhead.
The broker socket wait is spent in host processes, which the tracer does not stop.
One untraced warm-up commit took 349 ms against 298 ms and 207 ms for the traced ones,
so one sample shows no visible overhead under this load.
The overhead was not measured, and that one comparison does not bound it.

## Results

Milliseconds over the 10 counted commits.
Spread is the minimum to maximum, and the 3rd to 8th of the 10 sorted values.

| Step | Median | Min–max | 3rd–8th |
|---|---:|---:|---:|
| Whole commit | 173.3 | 136.1–550.0 | 147.9–301.0 |
| Shim script | 0.9 | 0.7–1.9 | 0.8–1.1 |
| lym start | 25.1 | 17.5–139.2 | 20.4–64.3 |
| Version check | 2.9 | 2.2–9.1 | 2.6–3.2 |
| Config listing | 3.2 | 2.2–16.9 | 2.8–4.6 |
| rev-parse and hub config reads | 8.8 | 5.9–42.0 | 6.4–19.7 |
| Commit-hook lookup | 2.4 | 1.7–12.8 | 2.2–5.3 |
| **Broker socket wait** | **128.6** | **104.4–391.5** | **107.6–186.2** |
| Shim tail | 2.1 | 1.3–11.6 | 1.8–2.4 |

Per-commit values, in segment order:

| Repeat | Whole | Script | lym start | Version | Config | rev-parse | Hooks | Socket | Tail |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| 1 | 147.9 | 0.8 | 22.5 | 3.0 | 3.5 | 6.2 | 2.2 | 107.6 | 2.2 |
| 2 | 301.0 | 1.3 | 76.4 | 3.1 | 3.8 | 19.7 | 5.3 | 186.2 | 5.2 |
| 3 | 432.9 | 1.1 | 139.2 | 8.7 | 10.8 | 21.2 | 9.3 | 240.2 | 2.4 |
| 4 | 550.0 | 1.9 | 64.3 | 9.1 | 16.9 | 42.0 | 12.8 | 391.5 | 11.6 |
| 5 | 203.4 | 0.8 | 44.4 | 2.4 | 2.8 | 7.3 | 2.5 | 141.3 | 2.0 |
| 6 | 136.1 | 0.7 | 17.5 | 2.2 | 2.2 | 5.9 | 1.8 | 104.4 | 1.3 |
| 7 | 144.8 | 0.9 | 21.5 | 2.7 | 3.0 | 6.4 | 1.7 | 106.8 | 1.8 |
| 8 | 157.9 | 0.9 | 19.5 | 2.6 | 2.8 | 7.8 | 2.3 | 120.0 | 1.9 |
| 9 | 154.4 | 0.8 | 20.4 | 2.8 | 3.0 | 9.9 | 2.2 | 113.8 | 1.5 |
| 10 | 188.7 | 1.0 | 27.8 | 3.2 | 4.6 | 10.2 | 2.5 | 137.1 | 2.4 |

## Findings

1. **The broker socket wait is the largest step**: a median of 128.6 ms, 74% of the whole commit's median.
   It holds the socket round trip, the broker's placement reads (tmux pane listing, `git worktree list`, identity records and config reads)
   and the host part, the sandbox launcher's start included.
   Those three cannot be split from inside the sandbox:
   the broker's reply carries the commit's output and no timings, and no host log is readable there.
2. **The commit hooks cost only their lookup**, a median of 2.4 ms.
   The repository has no `pre-commit`, `prepare-commit-msg`, `commit-msg` or `post-commit` hook,
   and the hooks path the shim passes to host git holds only `post-checkout`, so no hook runs on a commit.
3. **lym's own start is the largest step inside the sandbox**: a median of 25.1 ms before the first git lookup,
   and the one with the largest maximum inside the sandbox, up to 139.2 ms.
   The shim's git lookups together take a median of 16.7 ms,
   the median of the per-commit sums of the Version, Config, rev-parse and Hooks columns;
   the figure includes the hub config file reads that the rev-parse segment holds.
4. The three slowest commits, repeats 2 to 4, have every segment longer than its median,
   the socket wait most in absolute terms over the three together.
   Other load on the machine is the likely cause; it was not measured for these repeats.

## Proposal

Have the broker time its own steps and return them in its reply:
socket receive, each placement read, the launcher start and the host `git commit`,
with the shim writing them to its trace log beside its own spans.
That is the change that makes the cut measurable;
running this study again after it names which host step to cut first.
