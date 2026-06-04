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
| Gomponents | Small | 3,990 | 4,096 | 8 |
| Gomponents static component | Small | 220 | 1,840 | 2 |
| html/template | Small | 287 | 1,968 | 4 |
| Gomponents | Medium | 20,968 | 32,768 | 11 |
| Gomponents static component | Medium | 857 | 9,520 | 2 |
| html/template | Medium | 935 | 9,648 | 4 |
| Gomponents | Big | 97,786 | 131,072 | 13 |
| Gomponents static component | Big | 2,900 | 49,200 | 2 |
| html/template | Big | 3,020 | 49,328 | 4 |

## Comparison

Normal gomponents is slower than static `html/template` for static HTML because it still walks the component tree each render:

- Small: `html/template` is about 13.9x faster.
- Medium: `html/template` is about 22.4x faster.
- Big: `html/template` is about 32.4x faster.

`staticComponent` removes that repeated tree-rendering cost by rendering once and writing cached HTML after that. Compared with normal gomponents:

- Small: static component is about 18.1x faster.
- Medium: static component is about 24.5x faster.
- Big: static component is about 33.7x faster.

Against static `html/template`, cached gomponents is slightly faster in this run:

- Small: gomponents static component is about 1.30x faster.
- Medium: gomponents static component is about 1.09x faster.
- Big: gomponents static component is about 1.04x faster.

It also allocates less: 2 allocs/op for cached gomponents vs 4 allocs/op for `html/template`.
