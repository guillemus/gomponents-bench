# gomponents-bench

Benchmarks `maragu.dev/gomponents` against Go standard library `html/template` using one large dashboard component.

Run:

```sh
go test -bench=. -benchmem -count=5
```

Current local run on Apple M4 Pro:

```txt
BenchmarkGomponentsBuildAndRender-14            ~104 µs/op   172722 B/op   3304 allocs/op
BenchmarkHTMLTemplateExecute-14                 ~309 µs/op   153665 B/op   5509 allocs/op
BenchmarkGomponentsBuildAndRenderDiscard-14      ~82 µs/op   107160 B/op   3293 allocs/op
BenchmarkHTMLTemplateExecuteDiscard-14          ~283 µs/op   114054 B/op   5500 allocs/op
```

In this benchmark, gomponents is about 3x faster than `html/template` execution, with fewer allocations but more bytes allocated when writing into a growing `bytes.Buffer`.
