package gomponents_bench

import (
	"bytes"
	"fmt"
	"html/template"
	"io"
	"strconv"
	"sync"
	"testing"

	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
)

type BenchPage struct {
	Title string
	User  BenchUser
	Stats []BenchStat
	Cards []BenchCard
	Rows  []BenchRow
}

type BenchUser struct{ Name, Email, Avatar string }

type BenchStat struct {
	Label, Value, Delta string
	Good                bool
}

type BenchCard struct {
	Name, Description, Status string
	Progress                  int
	Tags                      []string
}

type BenchRow struct {
	ID                         int
	Name, Owner, State, Amount string
	Score                      int
}

type benchCase struct {
	name             string
	data             BenchPage
	staticNode       g.Node
	cachedStaticNode g.Node
	staticTmpl       *template.Template
	dynTmpl          *template.Template
}

var cases = []benchCase{
	newBenchCase("Small", 2, 2, 4),
	newBenchCase("Medium", 8, 12, 40),
	newBenchCase("Big", 24, 48, 240),
}

var sink int

func BenchmarkGomponentsStatic(b *testing.B) {
	for _, c := range cases {
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				var buf bytes.Buffer
				if err := c.staticNode.Render(&buf); err != nil {
					b.Fatal(err)
				}
				sink += buf.Len()
			}
		})
	}
}

func BenchmarkGomponentsCachedStatic(b *testing.B) {
	for _, c := range cases {
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				var buf bytes.Buffer
				if err := c.cachedStaticNode.Render(&buf); err != nil {
					b.Fatal(err)
				}
				sink += buf.Len()
			}
		})
	}
}

func BenchmarkHTMLTemplateStatic(b *testing.B) {
	for _, c := range cases {
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				var buf bytes.Buffer
				if err := c.staticTmpl.Execute(&buf, nil); err != nil {
					b.Fatal(err)
				}
				sink += buf.Len()
			}
		})
	}
}

func BenchmarkGomponentsDynamic(b *testing.B) {
	for _, c := range cases {
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				var buf bytes.Buffer
				if err := dynamicPage(c.data).Render(&buf); err != nil {
					b.Fatal(err)
				}
				sink += buf.Len()
			}
		})
	}
}

func BenchmarkHTMLTemplateDynamic(b *testing.B) {
	for _, c := range cases {
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				var buf bytes.Buffer
				if err := c.dynTmpl.Execute(&buf, c.data); err != nil {
					b.Fatal(err)
				}
				sink += buf.Len()
			}
		})
	}
}

func BenchmarkGomponentsDynamicDiscard(b *testing.B) {
	for _, c := range cases {
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if err := dynamicPage(c.data).Render(io.Discard); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkHTMLTemplateDynamicDiscard(b *testing.B) {
	for _, c := range cases {
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if err := c.dynTmpl.Execute(io.Discard, c.data); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func newBenchCase(name string, stats, cards, rows int) benchCase {
	data := makePage(stats, cards, rows)
	staticNode := staticPage(stats, cards, rows)
	return benchCase{
		name:             name,
		data:             data,
		staticNode:       staticNode,
		cachedStaticNode: staticComponent(staticNode),
		staticTmpl:       template.Must(template.New(name + "Static").Parse(staticTemplate(stats, cards, rows))),
		dynTmpl:          template.Must(template.New(name + "Dynamic").Parse(dynamicTemplate)),
	}
}

func makePage(statsN, cardsN, rowsN int) BenchPage {
	p := BenchPage{
		Title: "Operations dashboard",
		User:  BenchUser{"Ada Lovelace", "ada@example.com", "/avatars/ada.png"},
	}
	for i := range statsN {
		p.Stats = append(p.Stats, BenchStat{
			fmt.Sprintf("Metric %02d", i),
			fmt.Sprintf("%d", 1000+i*37),
			fmt.Sprintf("%+d%%", i%9-3),
			i%3 != 0,
		})
	}
	for i := range cardsN {
		p.Cards = append(p.Cards, BenchCard{
			fmt.Sprintf("Project %02d", i),
			"Escaped dynamic text with nested component content.",
			[]string{"active", "review", "paused"}[i%3],
			20 + i%80,
			[]string{"go", "html", "templates", "bench"},
		})
	}
	for i := range rowsN {
		p.Rows = append(p.Rows, BenchRow{
			1000 + i,
			fmt.Sprintf("Invoice %03d", i),
			fmt.Sprintf("Owner %02d", i%11),
			[]string{"paid", "pending", "failed"}[i%3],
			fmt.Sprintf("$%d.%02d", 900+i*19, i%100),
			50 + i%50,
		})
	}
	return p
}

func staticPage(statsN, cardsN, rowsN int) g.Node {
	return dynamicPage(makePage(statsN, cardsN, rowsN))
}

func staticComponent(n g.Node) g.Node {
	var once sync.Once
	var html string
	var renderErr error
	return g.NodeFunc(func(w io.Writer) error {
		once.Do(func() {
			var b bytes.Buffer
			renderErr = n.Render(&b)
			html = b.String()
		})
		if renderErr != nil {
			return renderErr
		}
		_, err := io.WriteString(w, html)
		return err
	})
}

func dynamicPage(p BenchPage) g.Node {
	return h.Doctype(
		h.HTML(
			h.Lang("en"),
			h.Head(
				h.Meta(h.Charset("utf-8")),
				h.TitleEl(g.Text(p.Title)),
			),
			h.Body(
				h.Header(
					h.Nav(
						h.A(h.Href("/"), g.Text("Home")),
						h.A(h.Href("/reports"), g.Text("Reports")),
					),
					h.Div(
						h.Img(h.Src(p.User.Avatar), h.Alt("")),
						h.Strong(g.Text(p.User.Name)),
						h.Span(g.Text(p.User.Email)),
					),
				),
				h.Main(
					h.Section(
						h.H1(g.Text(p.Title)),
						h.P(g.Text("Server rendered benchmark page.")),
					),
					stats(p.Stats),
					cards(p.Cards),
					table(p.Rows),
				),
			),
		),
	)
}

func stats(items []BenchStat) g.Node {
	return h.Section(
		h.Class("stats"),
		g.Map(items, func(s BenchStat) g.Node {
			cls := "bad"
			if s.Good {
				cls = "good"
			}
			return h.Article(
				h.Class(cls),
				h.P(g.Text(s.Label)),
				h.Strong(g.Text(s.Value)),
				h.Span(g.Text(s.Delta)),
			)
		}),
	)
}

func cards(items []BenchCard) g.Node {
	return h.Section(
		h.Class("cards"),
		g.Map(items, func(c BenchCard) g.Node {
			return h.Article(
				h.Class("card "+c.Status),
				h.H2(g.Text(c.Name)),
				h.P(g.Text(c.Description)),
				h.Progress(
					h.Value(strconv.Itoa(c.Progress)),
					h.Max("100"),
				),
				h.Ul(
					g.Map(c.Tags, func(t string) g.Node {
						return h.Li(g.Text(t))
					}),
				),
			)
		}),
	)
}

func table(rows []BenchRow) g.Node {
	return h.Table(
		h.THead(
			h.Tr(
				h.Th(g.Text("ID")),
				h.Th(g.Text("Name")),
				h.Th(g.Text("Owner")),
				h.Th(g.Text("State")),
				h.Th(g.Text("Score")),
				h.Th(g.Text("Amount")),
			),
		),
		h.TBody(
			g.Map(rows, func(r BenchRow) g.Node {
				return h.Tr(
					h.Data("state", r.State),
					h.Td(g.Text(strconv.Itoa(r.ID))),
					h.Td(g.Text(r.Name)),
					h.Td(g.Text(r.Owner)),
					h.Td(g.Text(r.State)),
					h.Td(g.Text(strconv.Itoa(r.Score))),
					h.Td(g.Text(r.Amount)),
				)
			}),
		),
	)
}

func staticTemplate(statsN, cardsN, rowsN int) string {
	var b bytes.Buffer
	dynamicPage(makePage(statsN, cardsN, rowsN)).Render(&b)
	return b.String()
}

const dynamicTemplate = `<!doctype html>
<html lang="en">
<head>
	<meta charset="utf-8">
	<title>{{.Title}}</title>
</head>
<body>
	<header>
		<nav>
			<a href="/">Home</a>
			<a href="/reports">Reports</a>
		</nav>
		<div>
			<img src="{{.User.Avatar}}" alt="">
			<strong>{{.User.Name}}</strong>
			<span>{{.User.Email}}</span>
		</div>
	</header>
	<main>
		<section>
			<h1>{{.Title}}</h1>
			<p>Server rendered benchmark page.</p>
		</section>
		<section class="stats">
			{{range .Stats}}
				<article class="{{if .Good}}good{{else}}bad{{end}}">
					<p>{{.Label}}</p>
					<strong>{{.Value}}</strong>
					<span>{{.Delta}}</span>
				</article>
			{{end}}
		</section>
		<section class="cards">
			{{range .Cards}}
				<article class="card {{.Status}}">
					<h2>{{.Name}}</h2>
					<p>{{.Description}}</p>
					<progress value="{{.Progress}}" max="100"></progress>
					<ul>
						{{range .Tags}}
							<li>{{.}}</li>
						{{end}}
					</ul>
				</article>
			{{end}}
		</section>
		<table>
			<thead>
				<tr>
					<th>ID</th>
					<th>Name</th>
					<th>Owner</th>
					<th>State</th>
					<th>Score</th>
					<th>Amount</th>
				</tr>
			</thead>
			<tbody>
				{{range .Rows}}
					<tr data-state="{{.State}}">
						<td>{{.ID}}</td>
						<td>{{.Name}}</td>
						<td>{{.Owner}}</td>
						<td>{{.State}}</td>
						<td>{{.Score}}</td>
						<td>{{.Amount}}</td>
					</tr>
				{{end}}
			</tbody>
		</table>
	</main>
</body>
</html>`
