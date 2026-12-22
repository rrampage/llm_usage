`llm_usage` is an offline-first local usage reporter for AI coding harnesses inspired by [ccusage](https://github.com/ccusage/ccusage). It normalizes token/cost records from Claude Code, Codex, pi-agent, Gemini CLI, Google Antigravity, OpenCode, and Crush, then reports daily/weekly/monthly, session, or model totals.

Normal reporting does not make network requests. The only network-capable production command is the explicit `llm_usage pricing update` operation.

## Build

The module targets **Go 1.26** and uses `modernc.org/sqlite`, a pure-Go, CGO-free SQLite driver, for harnesses whose authoritative history is stored in
SQLite.

```sh
go build -o llm_usage .
```

Local builds report dev by default. To build with an explicit version:

```sh
make build VERSION=0.1.3
```

To create and push an annotated release tag from the current clean master commit:

```sh
make release VERSION=0.1.3
```

To install the command into your Go bin directory:

```sh
go install github.com/rrampage/llm_usage@latest
```

To install a specific release:

```sh
go install github.com/rrampage/llm_usage@v0.1.0
```


## Profiling

Run `make profile` to build `llm_usage-profile` with the `profile` build tag.
The regular build ignores both profiling variables. Set either or both to
fresh file paths. Existing files are never overwritten.

```sh
make profile
LLM_USAGE_CPUPROFILE=run-cpu.pprof LLM_USAGE_ALLOCPROFILE=run-alloc.pprof ./llm_usage-profile
go tool pprof -top -cum ./llm_usage-profile run-cpu.pprof
go tool pprof -top -alloc_space ./llm_usage-profile run-alloc.pprof
```

Append `--harness claude` or `--harness codex` to the report command to
isolate one parser. CPU samples include parallel workers, so their total
can exceed elapsed time. The allocation profile estimates cumulative bytes
allocated over the run, including memory already freed.

## Usage

```sh
llm_usage                 # equivalent to: llm_usage daily (last 3 months by default)
llm_usage --all           # daily report across all history
llm_usage weekly
llm_usage monthly
llm_usage session
llm_usage model
llm_usage daily --harness codex
llm_usage monthly --harness crush --path crush=/src/project/.crush
llm_usage daily --harness claude --model claude-sonnet-4-20250514
```

Period reports group by **period x model** across harnesses and end with a
`TOTAL` row.

Useful filters/overrides:

```sh
llm_usage --since 2026-09-01 --until 2026-09-03
llm_usage --all           # disable the default 3-month cutoff for daily reports
llm_usage --json
llm_usage daily --path opencode=/tmp/opencode --path crush=/src/project/.crush
```

## Running with limited memory

Claude and Codex limit file parsing workers to the available Go parallelism.
On a small machine you can reduce parallelism and set a soft memory limit
for the Go runtime for a single report.

```sh
GOMAXPROCS=2 GOMEMLIMIT=20MiB llm_usage
```

Peak process memory can exceed this limit. Large records and long histories
need space for line buffers and deduplication. A lower limit can also cause
more frequent garbage collection.
