# Go Curriculum — Beginner to Advanced

![Go](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white)
![Tests](https://img.shields.io/badge/tests-72-brightgreen)
![Dependencies](https://img.shields.io/badge/dependencies-0-blue)
![Phases](https://img.shields.io/badge/phases-8-8A2BE2)

A self-checking Go course. Every concept has exercises; every exercise has tests.
You are done with a phase when `go test ./phaseN...` is green.

**72 tests across 8 phases, ~100 exercise stubs. Zero dependencies — builds and runs offline.**

## Setup

```bash
export PATH="$PATH:/usr/local/go/bin"   # already installed: go1.26.5
cd /home/pos-gateway/go-curriculum
go test ./...                            # everything panics with "TODO" — that is the starting line
```

Reference solutions live in `solutions/` (a separate module, all 72 tests green):

```bash
cd solutions && go test ./...            # prove the answers work
cd .. && go test ./...                   # your work
```

`solutions/` has its own `go.mod`, so `./...` from the root never walks into it
and never shows you green tests you did not earn.

Add the `PATH` line to `~/.bashrc` so you stop typing it.

## Workflow

```bash
go test ./phase1basics                        # run one phase
go test ./phase1basics -run TestFib            # run one test
go test ./phase1basics -v                      # see t.Log output and per-test results
go test -race ./phase5concurrency              # MANDATORY for phases 5, 6, 8
go test ./phase8advanced -bench . -benchmem    # the benchmarks in perf_test.go
go vet ./...                                   # real bugs: printf mistakes, lost locks, bad tags
gofmt -l .                                     # never argue about formatting; `gofmt -w .` fixes
go doc strings.Builder                         # stdlib docs, offline, in the terminal
```

Loop: run the phase → read the first panic → open the function above it →
delete `panic("TODO: ...")` → write code → rerun.

Every stub panics, so the package compiles and fails at run time. A *compile*
error means you broke something structural — fix that first.

Go's compiler is far quieter than Rust's. Nothing stops you from sharing a slice's
backing array, mutating a copy, or leaking a goroutine. The tests are the thing
that catches you, and `-race` catches what the tests cannot.

## The phases

| # | Package | Topic | Tests |
|---|---------|-------|-------|
| 1 | `phase1basics` | Types, control flow, functions, defer/recover | 10 |
| 2 | `phase2collections` | Slices, maps, strings, runes, aliasing | 13 |
| 3 | `phase3structs` | Structs, methods, pointers, embedding | 7 |
| 4 | `phase4interfaces` | Interfaces, type switches, errors, wrapping | 8 |
| 5 | `phase5concurrency` | Goroutines, channels, select, sync | 9 |
| 6 | `phase6context` | Context, cancellation, pipelines, atomics | 7 |
| 7 | `phase7generics` | Generics, iterators, io, encoding/json | 10 |
| 8 | `phase8advanced` | Reflection, unsafe, pooling, memory layout, fuzzing | 8 + 4 benchmarks + 1 fuzz target |

Each has a worked answer in `solutions/<same package>/`.

### Phase 1 — Basics
`:=` vs `var`, zero values, named results, multiple returns, integer overflow
(defined and silent, unlike Rust), closures capturing by reference, `defer` LIFO,
`panic`/`recover`, runes vs bytes.
**Gate:** you return `(T, error)` by reflex and you can predict what a closure captures.

### Phase 2 — Collections *(the hard one — do not rush it)*
A slice is a `(pointer, len, cap)` view over an array. Copying the slice copies
the view, not the data. `append` may or may not allocate, and when it does not,
it writes into memory someone else can see. Plus: nil map writes panic, map
iteration order is randomised on purpose, `len(s)` is bytes and not characters.
**Gate:** you can explain why `append(a, b...)` is dangerous when `cap(a) > len(a)`,
and why `Matrix` needs one `make` per row.

### Phase 3 — Structs & methods
Value vs pointer receivers, the zero value as a usable value, embedding as
composition (not inheritance — there is no virtual dispatch), constructors that
validate, and why `for _, x := range xs { x.Mutate() }` silently does nothing.
**Gate:** you can say which receiver a method needs before you write its body.

### Phase 4 — Interfaces & errors
Implicit satisfaction, small consumer-side interfaces, type switches,
`errors.Is` / `errors.As` / `%w` / `errors.Join`, sentinel errors, and the
typed-nil trap: an interface holding a nil `*T` is **not** nil.
**Gate:** you never string-match an error, and you know why functions return
`error` and never `*MyError`.

### Phase 5 — Concurrency
`go`, channel direction in the type, who closes (the sender, always), `select`,
`sync.WaitGroup`, `Mutex` vs `RWMutex`, `sync.Once`, and index-aligned results
that need no lock at all.
**Gate:** you never start a goroutine without knowing how it stops, and you run
concurrency tests with `-race` without being told.

### Phase 6 — Context & cancellation
`ctx` as the first parameter, never in a struct; `select` against `ctx.Done()`;
timeouts; retry with cancellation; `errgroup` written by hand; a counting
semaphore for bounded fan-out; buffered result channels so abandoned goroutines
can still exit; `atomic.Int64`.
**Gate:** you can point at the exact line where each goroutine you spawned exits.

### Phase 7 — Generics & the stdlib interfaces
Type parameters and inference, `~` in constraints, `cmp.Ordered`, generic
containers, range-over-func iterators (`iter.Seq2`), `io.Reader`/`io.Writer`
decorators, `bufio.Scanner` (and its `Err()`), struct tags and `encoding/json`.
**Gate:** you know when a generic beats an interface — and when it does not.

### Phase 8 — Advanced
Reflection (`reflect.Type`, struct tags, `IsNil` and the kinds it panics on),
`unsafe.Sizeof` and struct field alignment, `sync.Pool`, memoisation, recovering
a panic in the goroutine that panicked, benchmarks with `b.Loop()`, and
property-based fuzzing with `f.Fuzz`.
**Gate:** you can read `encoding/json`'s source and explain how it finds your fields.

## Suggested pace

Full-time ~3 weeks, evenings ~8 weeks.

| Week (evenings) | Do |
|---|---|
| 1 | Phase 1 + start Phase 2 |
| 2 | Phase 2 until it is boring. Re-read "Go Slices: usage and internals" after solving it. |
| 3 | Phase 3 |
| 4 | Phase 4 |
| 5 | Phase 5 (always with `-race`) |
| 6 | Phase 6 |
| 7 | Phase 7 |
| 8 | Phase 8 + pick a capstone |

## Capstones (after Phase 8 — these are where it sticks)

Ranked by difficulty. Build in a fresh `go mod init`, standard library only.

1. **`grep` clone** — walk dirs with `filepath.WalkDir`, stream with `bufio`,
   colored output, `flag` for args. Teaches: io, errors, CLI ergonomics.
2. **JSON parser + serializer** — hand-written lexer and recursive-descent parser
   to a `Value` type. Teaches: interfaces, recursion, error positions.
3. **HTTP JSON API** — `net/http` + `http.ServeMux` (it has routing since 1.22),
   middleware as `func(http.Handler) http.Handler`, graceful shutdown with
   `Server.Shutdown(ctx)`, table-driven tests with `httptest`. Teaches: the job.
4. **Concurrent web crawler** — bounded workers, dedup, `context` cancellation,
   politeness delays. Teaches: Phases 5 and 6 for real.
5. **Key-value store with a write-ahead log** — append-only file, crash recovery,
   compaction, `sync.RWMutex` around the index. Teaches: io, durability thinking.
6. **Interpreter for a toy language** — lexer, parser, tree-walking evaluator.
   Teaches: everything, plus profiling with `pprof`.

Optional stretch: rewrite one capstone with the ecosystem you deliberately did
not use here — `chi`, `sqlx`/`pgx`, `zap`/`slog`, `testify`, `golangci-lint`.

## Reference material

| Thing | Use it for |
|---|---|
| [A Tour of Go](https://go.dev/tour/) | Do it once, end to end, before Phase 1. |
| [Effective Go](https://go.dev/doc/effective_go) | The style baseline. Read it twice. |
| [Go by Example](https://gobyexample.com/) | When you want a snippet, not prose. |
| [stdlib docs](https://pkg.go.dev/std) | Daily. `go doc <pkg>.<Symbol>` works offline. |
| [The Go Blog](https://go.dev/blog/) | Slices, strings, errors, context, pipelines — the canonical explanations. |
| [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments) | Before you open a PR. Non-negotiable in most Go shops. |
| [The Go Memory Model](https://go.dev/ref/mem) | After Phase 6. Short, and it makes `-race` make sense. |
| [Go 101](https://go101.org/) | The details the Tour skips. |
| [Exercism Go track](https://exercism.org/tracks/go) | Extra reps with mentor feedback. |
| [Learn Go with Tests](https://quii.gitbook.io/learn-go-with-tests) | If TDD is how you learn best. |

## Self-assessment

You are past beginner when Phase 4 is green without help.
You are intermediate when Phase 6 is green and you stopped leaking goroutines.
You are advanced when Phase 8 is green and you built two capstones.

## Notes

- Every stub is `panic("TODO: implement X")`, so an unimplemented function
  compiles and fails loudly. Test output points straight at the file and line.
- Go's tooling is the curriculum's other half. `gofmt` and `go vet` are not
  optional extras; run them every time. Add `golangci-lint` in a real project.
- `-race` is not just for phase 5–6 tests. Run your capstones' tests with it too.
  It finds real bugs that pass every run without it.
- `solutions/<pkg>/` mirrors each exercise file with a worked answer and a
  comment explaining *why* that shape, not just what it does. Same tests, all
  passing. Open a solution only after your own attempt compiles — or after you
  are genuinely stuck for 30+ minutes. Reading it first converts an exercise
  into a tutorial.
- Where a solution takes a deliberate shortcut (`Memoize`'s single global lock,
  `TakeN` abandoning its producer), the comment names the ceiling and the real
  fix. Those comments are exercises too.
