# gomponents-bench

Benchmarks static HTML rendering for `maragu.dev/gomponents` and Go standard library `html/template` in three sizes.

Run:

```sh
go test -bench=. -benchmem -count=5
```

## What is compared

- `BenchmarkGomponents`: renders a normal prebuilt gomponents node tree each time.
- `BenchmarkGomponentsStaticComponent`: renders that node tree once, then writes cached HTML via `staticComponent`.
- `BenchmarkHTMLTemplate`: executes a parsed static `html/template`.

## Current local run

Apple M4 Pro, Go 1.26.2, `go test -bench=. -benchmem -count=5`.

Approximate averages:

| Case | Size | ns/op | B/op | allocs/op |
| --- | --- | ---: | ---: | ---: |
| Gomponents | Small | 4,525 | 5,408 | 11 |
| Gomponents static component | Small | 203 | 1,824 | 2 |
| html/template | Small | 260 | 1,952 | 4 |
| Gomponents | Medium | 23,759 | 34,336 | 16 |
| Gomponents static component | Medium | 784 | 9,504 | 2 |
| html/template | Medium | 865 | 9,632 | 4 |
| Gomponents | Big | 118,681 | 211,744 | 22 |
| Gomponents static component | Big | 2,687 | 49,184 | 2 |
| html/template | Big | 2,893 | 49,312 | 4 |

## Comparison

Normal gomponents is slower than static `html/template` for static HTML because it still walks the component tree each render:

- Small: `html/template` is about 17.4x faster.
- Medium: `html/template` is about 27.5x faster.
- Big: `html/template` is about 41.0x faster.

`staticComponent` removes that repeated tree-rendering cost by rendering once and writing cached HTML after that. Compared with normal gomponents:

- Small: static component is about 22.3x faster.
- Medium: static component is about 30.3x faster.
- Big: static component is about 44.2x faster.

Against static `html/template`, cached gomponents is slightly faster in this run:

- Small: gomponents static component is about 1.28x faster.
- Medium: gomponents static component is about 1.10x faster.
- Big: gomponents static component is about 1.08x faster.

It also allocates less: 2 allocs/op for cached gomponents vs 4 allocs/op for `html/template`.
