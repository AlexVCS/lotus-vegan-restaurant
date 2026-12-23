// Package menuview renders the Lotus menu (internal/menu): a rail of
// categories that follows the reader (ui.AnchoredRail, which folds into a
// bar under the header on phones), one section per category, and a search
// form with dietary filters that work as plain links and GET requests.
//
// A menu is a list to read, so dishes are rows of type, not cards: the
// order number, the name, the price, then what is in it.
package menuview

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/DonaldMurillo/gofastr/core-ui/html"
	"github.com/DonaldMurillo/gofastr/core-ui/interactive"
	"github.com/DonaldMurillo/gofastr/core/render"
	ui "github.com/DonaldMurillo/gofastr/framework/ui"

	"github.com/AlexVCS/lotus-vegan/internal/menu"
)

// Path is the menu page.
const Path = "/menu"

// ResultsPath and PreviewPath answer the search field as the reader types:
// the filtered menu for the menu page, the first few matches elsewhere.
const (
	ResultsPath = "/menu/results"
	PreviewPath = "/menu/preview"
)

// typingPause is how long, in milliseconds, the reader stops typing
// before the results follow.
const typingPause = 150

// previewItems is how many dishes a preview lists.
const previewItems = 5

// GroupID is the element id of a menu group ("#menu-appetizers").
func GroupID(slug string) string { return "menu-" + slug }

// DishID is the element id of a dish on the menu page ("#dish-raw-pasta").
func DishID(it menu.Item) string { return "dish-" + it.Slug() }

// DishPath is the address of a dish: its place on the full menu.
func DishPath(it menu.Item) string { return Path + "#" + DishID(it) }

// Query is what the reader asked for: search words and a dietary mark.
type Query struct{ Words, Dietary string }

// ParseQuery reads a Query from a raw URL query. An unknown dietary mark
// is dropped.
func ParseQuery(raw string) Query {
	v, _ := url.ParseQuery(raw)
	q := Query{Words: v.Get("q"), Dietary: v.Get("diet")}
	if _, ok := menu.DietaryInfo(q.Dietary); !ok {
		q.Dietary = ""
	}
	return q
}

// Search renders the search form: one field, and with filters the dietary
// choices, that GET the menu page. The runtime submits it in place;
// without JavaScript it is a normal form.
//
// The results also follow the typing. Only the field sends those requests,
// not the form, so Enter and the buttons keep navigating to the menu page.
//
// The choices are submit buttons, so picking one sends the words in the
// field too. The Search button carries the current choice and comes
// first, which makes it the one Enter presses.
func Search(ctx context.Context, q Query, filters bool) render.HTML {
	choice := func(label, key string) render.HTML {
		cfg := ui.ButtonConfig{Ctx: ctx, Label: label, Type: "submit", Variant: ui.ButtonSecondary,
			ExtraAttrs: html.Attrs{"name": "diet", "value": key, "aria-pressed": "false"}}
		if q.Dietary == key {
			cfg.Variant, cfg.Icon, cfg.ExtraAttrs["aria-pressed"] = ui.ButtonPrimary, "check", "true"
		}
		return ui.Button(cfg)
	}
	live := PreviewPath
	if filters {
		live = ResultsPath + "?diet=" + url.QueryEscape(q.Dietary)
	}
	field := interactive.LiveSearch(html.Div(html.DivConfig{Class: Style.Field()},
		ui.SearchInput(ui.SearchInputConfig{
			Ctx: ctx, Name: "q", ID: "menu-search", Value: q.Words,
			Label: "Search the menu", Placeholder: "Try tofu, pho or mango",
			ExtraAttrs: html.Attrs{"autocomplete": "off"},
		})), interactive.Get(live).OnSuccess(interactive.SetSignal(signal(live))), typingPause)
	rows := []render.HTML{html.Div(html.DivConfig{Class: Style.SearchRow()},
		field,
		ui.Button(ui.ButtonConfig{Ctx: ctx, Label: "Search", Type: "submit", ExtraAttrs: html.Attrs{"name": "diet", "value": q.Dietary}}))}
	if filters {
		choices := []render.HTML{choice("Everything", "")}
		for _, d := range menu.DietaryMarks {
			choices = append(choices, choice(d.Text, d.Key))
		}
		rows = append(rows, html.Div(html.DivConfig{Class: Style.Choices(), ExtraAttrs: html.Attrs{"role": "group", "aria-label": "Dietary options"}}, choices...))
	}
	return Style.Scope(html.Div(html.DivConfig{Class: Style.RootWith(RootVariants{Search: true})},
		ui.Form(ui.FormConfig{Ctx: ctx, Action: Path, Method: "GET", HideSubmit: true, Wide: true, ExtraAttrs: html.Attrs{"role": "search"}}, rows...)))
}

// signal names the client signal that carries a live path's answers. Each
// path has its own, so one page's results never land in another's.
func signal(path string) string {
	return strings.NewReplacer("/", "-", "?", "-", "=", "-").Replace(strings.Trim(path, "/"))
}

// Results is the menu as filtered by q, in the region that follows the
// search field.
func Results(ctx context.Context, q Query) render.HTML {
	return interactive.BindHTML(html.Div(html.DivConfig{}, results(ctx, q)),
		signal(ResultsPath+"?diet="+url.QueryEscape(q.Dietary)))
}

func results(ctx context.Context, q Query) render.HTML {
	return render.Join(Result(q), Render(ctx, q))
}

// Preview is the region, empty until the reader types, that lists the
// first matches under a search field away from the menu page.
func Preview() render.HTML {
	return interactive.BindHTML(html.Div(html.DivConfig{}), signal(PreviewPath))
}

func preview(q Query) render.HTML {
	if strings.TrimSpace(q.Words) == "" {
		return ""
	}
	m := menu.Data.Filter(q.Words, "")
	n := m.Count()
	parts := []render.HTML{html.Div(html.DivConfig{Class: Style.PreviewStatus(), ExtraAttrs: html.Attrs{"role": "status"}},
		render.Text(resultText(q, n)))}
	// With room for only a few, dishes named for the words come first.
	var named, rest []render.HTML
	for _, g := range m.Groups {
		for _, it := range g.Items {
			if it.Named(q.Words) {
				named = append(named, dish(it, ""))
			} else {
				rest = append(rest, dish(it, ""))
			}
		}
	}
	rows := append(named, rest...)
	rows = rows[:min(len(rows), previewItems)]
	if n > 0 {
		parts = append(parts, html.UnorderedList(html.ListConfig{Class: Style.Dishes()}, rows...))
	}
	if n > previewItems {
		parts = append(parts, ui.Link(ui.LinkConfig{
			Href: Path + "?" + url.Values{"q": {q.Words}}.Encode(), Text: fmt.Sprintf("See all %d matches", n)}))
	}
	return Style.Scope(html.Div(html.DivConfig{Class: Style.RootWith(RootVariants{Preview: true})}, parts...))
}

// ServeResults answers ResultsPath.
func ServeResults(w http.ResponseWriter, r *http.Request) {
	writeHTML(w, results(r.Context(), ParseQuery(r.URL.RawQuery)))
}

// ServePreview answers PreviewPath.
func ServePreview(w http.ResponseWriter, r *http.Request) {
	writeHTML(w, preview(ParseQuery(r.URL.RawQuery)))
}

func writeHTML(w http.ResponseWriter, h render.HTML) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	// A fragment is no page: keep it out of search engines.
	w.Header().Set("X-Robots-Tag", "noindex")
	_, _ = w.Write([]byte(h))
}

// Result says how many items a search found, with a way back to the full
// menu. With nothing asked for it renders nothing.
func Result(q Query) render.HTML {
	if q.Words == "" && q.Dietary == "" {
		return ""
	}
	return Style.Scope(html.Div(html.DivConfig{Class: Style.RootWith(RootVariants{Result: true}), ExtraAttrs: html.Attrs{"role": "status"}},
		html.Span(html.TextConfig{}, render.Text(resultText(q, menu.Data.Filter(q.Words, q.Dietary).Count()))),
		ui.Link(ui.LinkConfig{Href: Path, Text: "Show the full menu"})))
}

// Render renders the menu as filtered by q, under the allergy note.
func Render(ctx context.Context, q Query) render.HTML {
	m := menu.Data.Filter(q.Words, q.Dietary)

	head := []render.HTML{
		html.Div(html.DivConfig{ID: "allergy-note", Class: Style.Allergy()},
			ui.Callout(ui.CalloutConfig{Title: m.AllergyNote.Label, Variant: ui.StatusWarning, Standing: true}, render.Text(m.AllergyNote.Text))),
	}
	if len(m.Groups) == 0 {
		return Style.Scope(html.Div(html.DivConfig{Class: Style.RootWith(RootVariants{Menu: true})}, head...))
	}

	rail := make([]ui.RailItem, 0, len(m.Groups))
	sections := make([]render.HTML, 0, len(m.Groups))
	for _, g := range m.Groups {
		rail = append(rail, ui.RailItem{Anchor: GroupID(g.Slug), Text: g.NavLabel})
		sections = append(sections, group(g))
	}
	return Style.Scope(html.Div(html.DivConfig{Class: Style.RootWith(RootVariants{Menu: true})},
		html.Div(html.DivConfig{Class: Style.Layout()},
			html.Div(html.DivConfig{Class: Style.Rail()},
				ui.AnchoredRail(ui.AnchoredRailConfig{
					Ctx: ctx, ID: "menu-rail", Label: "Menu categories", Items: rail,
					ObserveSelector: "#menu-list", TargetSelector: "section[id]",
					PhoneSheet: true, PhoneSheetTop: true,
				})),
			html.Div(html.DivConfig{ID: "menu-list", Class: Style.List()}, append(append(head, sections...),
				html.Paragraph(html.TextConfig{Class: Style.Description()}, render.Text("No exchanges on menu items.")))...),
		)))
}

func resultText(q Query, n int) string {
	kind := map[string]string{"gf": "gluten-free ", "sf": "soy-free "}[q.Dietary]
	what := kind + "matches"
	switch {
	case n == 1:
		what = kind + "match"
	case q.Words == "":
		what = kind + "choices"
	}
	if n == 0 {
		return fmt.Sprintf("No %s for “%s”. Try another dish or ingredient.", what, q.Words)
	}
	if q.Words == "" {
		return fmt.Sprintf("%d %s", n, what)
	}
	return fmt.Sprintf("%d %s for “%s”", n, what, q.Words)
}

func group(g menu.Group) render.HTML {
	id := GroupID(g.Slug)
	items := make([]render.HTML, 0, len(g.Items))
	for _, it := range g.Items {
		items = append(items, dish(it, DishID(it)))
	}
	var note render.HTML
	if g.Note != "" {
		note = html.Paragraph(html.TextConfig{Class: Style.Note()}, render.Text(g.Note))
	}
	return html.Section(html.SectionConfig{ID: id, LabelledBy: id + "-title", Class: Style.Group()},
		html.Heading(html.HeadingConfig{Level: 2, ID: id + "-title", Class: Style.GroupTitle()}, render.Text(g.Title)),
		note,
		html.UnorderedList(html.ListConfig{Class: Style.Dishes()}, items...))
}

// dish is one row of the menu. id is its element id, or empty where the
// row is a copy of the menu's (the search preview).
func dish(it menu.Item, id string) render.HTML {
	number, name := it.SplitNumber()
	title := []render.HTML{}
	if number != "" {
		title = append(title, html.Span(html.TextConfig{Class: Style.Number()}, render.Text(number)), render.Text(" "))
	}
	title = append(title, render.Text(name))
	parts := []render.HTML{
		html.Heading(html.HeadingConfig{Level: 3, Class: Style.DishName()}, title...),
	}
	if it.Price != "" {
		// "Small $6.99 / Large $9.99" is one line per size.
		sizes := []render.HTML{}
		for _, size := range strings.Split(it.Price, " / ") {
			sizes = append(sizes, html.Span(html.TextConfig{Class: Style.PriceSize()}, render.Text(size)))
		}
		parts = append(parts, html.Div(html.DivConfig{Class: Style.Price()}, sizes...))
	}
	if it.Description != "" {
		parts = append(parts, html.Paragraph(html.TextConfig{Class: Style.Description()}, render.Text(it.Description)))
	}
	for _, k := range it.Kinds {
		parts = append(parts, html.Paragraph(html.TextConfig{Class: Style.Description()},
			html.Strong(html.TextConfig{}, render.Text(k.Name)), render.Text(": "+k.Ingredients)))
	}
	if len(it.Dietary) > 0 {
		marks := make([]render.HTML, 0, len(it.Dietary))
		for _, key := range it.Dietary {
			d, _ := menu.DietaryInfo(key)
			class := Style.Mark()
			if key == "sf" {
				class = Style.MarkSf()
			}
			marks = append(marks, html.Span(html.TextConfig{Class: class}, render.Text(strings.TrimSpace(d.Text+" "+it.DietaryNote))))
		}
		parts = append(parts, html.Div(html.DivConfig{Class: Style.Marks()}, marks...))
	}
	return html.ListItem(html.ListItemConfig{ID: id, Class: Style.Dish()}, parts...)
}
