package site

import (
	"context"
	"time"

	"github.com/DonaldMurillo/gofastr/core-ui/component"
	"github.com/DonaldMurillo/gofastr/core-ui/html"
	"github.com/DonaldMurillo/gofastr/core-ui/style"
	"github.com/DonaldMurillo/gofastr/core/render"
	ui "github.com/DonaldMurillo/gofastr/framework/ui"

	"github.com/AlexVCS/lotus-vegan/internal/menu"
	"github.com/AlexVCS/lotus-vegan/internal/menuview"
)

// HomeScreen answers a hungry visitor in order: what this place is and
// whether it is open, how to get the food, the Sunday buffet, what the
// food looks like, what is on the menu, and where to go.
type HomeScreen struct{ component.ContextOnly }

func (s *HomeScreen) RenderCtx(ctx context.Context) render.HTML {
	return ui.Stack(ui.StackConfig{Gap: ui.GapNone},
		ui.Themed(limeBand, html.Div(html.DivConfig{Class: HomeStyle.HeroBand()},
			ui.Container(ui.ContainerConfig{Width: ui.ContainerPage}, hero(time.Now())))),
		page(ways()),
		band(lotusBand, buffet()),
		table(),
		band(forestBand, menuBoard(ctx)),
		band(goldBand, pizza()),
		band(limeBand, visit()),
	)
}

// page is a section on the page's own background; band is one on a
// coloured band. Both keep the page column.
func page(content render.HTML) render.HTML {
	return ui.Container(ui.ContainerConfig{Width: ui.ContainerPage, Pad: ui.ContainerPadPage}, content)
}

func band(theme style.ThemeRef, content render.HTML) render.HTML {
	return ui.Themed(theme, page(content))
}

func text(s string) render.HTML { return render.Text(s) }

func para(class, s string) render.HTML {
	return html.Paragraph(html.TextConfig{Class: class}, text(s))
}

func statusPill(now time.Time) render.HTML {
	label, open := openStatus(now)
	tone := ui.StatusPillNeutral
	if open {
		tone = ui.StatusPillAccent
	}
	return ui.StatusPill(ui.StatusPillConfig{Label: label, Tone: tone, Dot: true})
}

func hero(now time.Time) render.HTML {
	copyColumn := html.Div(html.DivConfig{Class: HomeStyle.HeroCopy()},
		statusPill(now),
		html.Heading(html.HeadingConfig{Level: 1, ID: "home-title", Class: HomeStyle.HeroTitle()}, text("Food with peace at heart.")),
		html.Paragraph(html.TextConfig{Class: HomeStyle.VietnameseName(), ExtraAttrs: html.Attrs{"lang": "vi"}}, text("Nhà Hàng Chay Hoa Sen")),
		para(HomeStyle.HeroLede(), "100% vegan Vietnamese and Asian comfort food in Pinellas Park."),
		ui.Cluster(ui.ClusterConfig{Gap: ui.GapMD},
			ui.LinkButton(ui.LinkButtonConfig{Label: "See the menu", Href: menuview.Path, Size: ui.ButtonSizeLarge}),
			ui.LinkButton(ui.LinkButtonConfig{Label: "Pickup & delivery", Href: "#order", Variant: ui.ButtonSecondary, Size: ui.ButtonSizeLarge}),
		),
	)
	plate := html.Figure(html.FigureConfig{Class: HomeStyle.Plate()},
		html.Div(html.DivConfig{Class: HomeStyle.PlatePhoto()},
			ui.OptimizedImage(ui.OptimizedImageConfig{
				Src: "/assets/avocado-salad.jpg", Alt: "Avocado salad with spinach, tomato, cucumber, onion and glazed vegan protein",
				Width: 1067, Height: 800, Aspect: ui.ImageAspectSquare, Fit: ui.ImageFitCover, HighPriority: true,
			})),
		html.LinkHTML(html.LinkHTMLConfig{Href: "#buffet", Class: HomeStyle.Sticker(), Content: render.Join(
			html.Span(html.TextConfig{Class: HomeStyle.StickerTop()}, text("Every Sunday")), text(" "),
			html.Span(html.TextConfig{Class: HomeStyle.StickerMain()}, text("Vegan buffet")), text(" "),
			html.Span(html.TextConfig{Class: HomeStyle.StickerTop()}, text("12pm–5pm")),
		)}),
	)
	return html.Section(html.SectionConfig{LabelledBy: "home-title", Class: HomeStyle.Hero()}, copyColumn, plate)
}

// way is one way to get the food: pickup, delivery or a table.
func way(heading, line string, action render.HTML) render.HTML {
	return html.Div(html.DivConfig{Class: HomeStyle.Way()},
		html.Heading(html.HeadingConfig{Level: 2, Class: HomeStyle.WayTitle()}, text(heading)),
		para(HomeStyle.WayLine(), line),
		action)
}

func ways() render.HTML {
	delivery := make([]render.HTML, 0, len(deliveryServices))
	for _, s := range deliveryServices {
		delivery = append(delivery, ui.LinkButton(ui.LinkButtonConfig{
			Label: s.Name, Href: s.Href, External: true, Variant: ui.ButtonSecondary,
			ExtraAttrs: html.Attrs{"aria-label": "Order on " + s.Name + " (opens in a new tab)"},
		}))
	}
	return html.Section(html.SectionConfig{ID: "order", Label: "Ways to order", Class: HomeStyle.Ways()},
		way("Pick up", "Call either number to order.", callLinks()),
		way("Delivery", "Order through your favorite app.", ui.Cluster(ui.ClusterConfig{Gap: ui.GapMD}, delivery...)),
		way("Dine in", "6575 Park Blvd N, Pinellas Park.", ui.Cluster(ui.ClusterConfig{Gap: ui.GapMD}, directions(ui.ButtonSecondary))),
		para(HomeStyle.WaysNote(), "Sunday is buffet only, 12pm–5pm."),
	)
}

func directions(variant ui.ButtonVariant) render.HTML {
	return ui.LinkButton(ui.LinkButtonConfig{
		Label: "Get directions", Href: directionsURL, Icon: "map-pin", External: true, Variant: variant,
		ExtraAttrs: html.Attrs{"aria-label": "Get directions (opens Google Maps in a new tab)"},
	})
}

// callLinks are the pickup lines, one button per phone. The home page
// and the contact page share them.
func callLinks() render.HTML {
	links := make([]render.HTML, 0, len(phones))
	for _, p := range phones {
		links = append(links, ui.LinkButton(ui.LinkButtonConfig{
			Label: p.Display, Href: p.Tel, Icon: "phone",
			ExtraAttrs: html.Attrs{"aria-label": "Call " + p.Display},
		}))
	}
	return ui.Cluster(ui.ClusterConfig{Gap: ui.GapMD}, links...)
}

func buffet() render.HTML {
	prices := make([]render.HTML, 0, len(buffetPrices))
	for _, p := range buffetPrices {
		prices = append(prices, html.Div(html.DivConfig{Class: HomeStyle.PriceRow()},
			html.Span(html.TextConfig{}, text(p.Who)),
			html.Strong(html.TextConfig{Class: HomeStyle.PriceFigure()}, text(p.Price))))
	}
	return html.Section(html.SectionConfig{ID: "buffet", LabelledBy: "buffet-title", Class: HomeStyle.Buffet()},
		html.Div(html.DivConfig{Class: HomeStyle.BuffetCopy()},
			html.Heading(html.HeadingConfig{Level: 2, ID: "buffet-title", Class: HomeStyle.Poster()}, text("All you can eat, every Sunday")),
			para(HomeStyle.Lead(), "Our vegan buffet runs 12pm to 5pm, with many gluten-free options. On Sundays we serve the buffet only."),
		),
		html.Div(html.DivConfig{Class: HomeStyle.Prices(), ExtraAttrs: html.Attrs{"role": "group", "aria-label": "Buffet prices"}}, prices...),
	)
}

// table is the restaurant's motto on a table set with its food. Each plate
// opens the menu at that dish.
func table() render.HTML {
	parts := []render.HTML{html.Div(html.DivConfig{Class: HomeStyle.Motto()},
		html.Heading(html.HeadingConfig{Level: 2, ID: "story-title", Class: HomeStyle.MottoTitle()}, text("Be Vegan,"), html.BR(), text("Make Peace")),
		para(HomeStyle.MottoLine(), "Pick a plate to see it on the menu."),
		ui.LinkButton(ui.LinkButtonConfig{
			Label: "More photos on Instagram", Href: instagramURL, Icon: "instagram", External: true,
			ExtraAttrs: html.Attrs{"aria-label": "More photos on Instagram (opens in a new tab)"},
		}))}
	for _, p := range plates {
		href := menuview.Path
		if it, ok := menu.Data.Find(p.Name); ok {
			href = menuview.DishPath(it)
		}
		parts = append(parts, html.LinkHTML(html.LinkHTMLConfig{
			Href:  href,
			Class: HomeStyle.Seat() + " " + p.Place,
			Content: render.Join(
				html.Span(html.TextConfig{Class: HomeStyle.SeatPhoto()}, ui.OptimizedImage(ui.OptimizedImageConfig{
					Src: p.Src, Alt: p.Alt, Width: p.Width, Height: p.Height,
					Aspect: ui.ImageAspectSquare, Fit: ui.ImageFitCover,
				})),
				html.Span(html.TextConfig{Class: HomeStyle.SeatName()}, text(p.Name))),
		}))
	}
	return ui.Themed(chiliBand, html.Section(html.SectionConfig{ID: "story", LabelledBy: "story-title", Class: HomeStyle.Table()}, parts...))
}

// menuBoard is the menu in brief: a search, and every category as a line
// that opens the menu page there.
func menuBoard(ctx context.Context) render.HTML {
	rows := make([]render.HTML, 0, len(menu.Data.Groups))
	for _, g := range menu.Data.Groups {
		rows = append(rows, html.ListItem(html.ListItemConfig{},
			html.LinkHTML(html.LinkHTMLConfig{
				Href: menuview.Path + "#" + menuview.GroupID(g.Slug), Class: HomeStyle.BoardLink(),
				Content: render.Join(
					html.Span(html.TextConfig{Class: HomeStyle.BoardName()}, text(g.NavLabel)), text(" "),
					html.Span(html.TextConfig{Class: HomeStyle.BoardBlurb()}, text(menuBlurbs[g.Slug]))),
			})))
	}
	return ui.Section(ui.SectionConfig{
		ID: "menu", Band: true, Compact: true,
		Heading:     "What are you hungry for?",
		Description: "Search for a dish or an ingredient, or pick a category.",
	},
		ui.Stack(ui.StackConfig{Gap: ui.GapXL},
			menuview.Search(ctx, menuview.Query{}, false),
			menuview.Preview(),
			html.UnorderedList(html.ListConfig{Class: HomeStyle.Board()}, rows...),
		))
}

func pizza() render.HTML {
	size := func(size, price string) render.HTML {
		return html.Div(html.DivConfig{Class: HomeStyle.PriceRow()},
			html.Span(html.TextConfig{}, text(size)),
			html.Strong(html.TextConfig{Class: HomeStyle.PriceFigure()}, text(price)))
	}
	return html.Section(html.SectionConfig{LabelledBy: "pizza-title", Class: HomeStyle.Buffet()},
		html.Div(html.DivConfig{Class: HomeStyle.BuffetCopy()},
			html.Heading(html.HeadingConfig{Level: 2, ID: "pizza-title", Class: HomeStyle.Poster()}, text("Yes, we make pizza")),
			para(HomeStyle.Lead(), "Our dough is made here and tossed by hand, then topped with marinara, vegan cheese, vegan pepperoni, bell peppers, mushrooms and onion. It comes with a side salad."),
		),
		html.Div(html.DivConfig{Class: HomeStyle.Prices(), ExtraAttrs: html.Attrs{"role": "group", "aria-label": "Pizza prices"}},
			size("9-inch", "$18"), size("16-inch", "$26"), size("Extra topping", "$2")),
	)
}

func visit() render.HTML {
	return ui.Section(ui.SectionConfig{ID: "visit", Band: true, Compact: true, Heading: "Come eat with us"},
		html.Div(html.DivConfig{Class: HomeStyle.Visit()},
			html.Div(html.DivConfig{Class: HomeStyle.Address()},
				html.Paragraph(html.TextConfig{Class: HomeStyle.AddressText()}, text("6575 Park Blvd N"), html.BR(), text("Pinellas Park, FL 33781")),
				ui.Cluster(ui.ClusterConfig{Gap: ui.GapMD}, directions(ui.ButtonPrimary)),
			),
			hoursTable(),
		))
}

// hoursTable is the opening hours, shared with the contact page.
func hoursTable() render.HTML {
	rows := make([]render.HTML, 0, len(hoursRows))
	for _, r := range hoursRows {
		row := []render.HTML{para(HoursStyle.Days(), r.Days), para(HoursStyle.Time(), r.Hours)}
		if r.Note != "" {
			row = append(row, para(HoursStyle.Note(), r.Note))
		}
		rows = append(rows, html.Div(html.DivConfig{Class: HoursStyle.Row()}, row...))
	}
	return HoursStyle.Scope(html.Div(html.DivConfig{ExtraAttrs: html.Attrs{"role": "group", "aria-label": "Opening hours"}}, rows...))
}
