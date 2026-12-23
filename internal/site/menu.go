package site

import (
	"context"

	"github.com/DonaldMurillo/gofastr/core-ui/component"
	"github.com/DonaldMurillo/gofastr/core-ui/html"
	"github.com/DonaldMurillo/gofastr/core/render"
	ui "github.com/DonaldMurillo/gofastr/framework/ui"

	"github.com/AlexVCS/lotus-vegan/internal/menuview"
)

// MenuScreen is the menu page: search and dietary filters on the forest
// band, then the whole menu on paper. The query string holds the search,
// so a filtered menu can be linked and shared.
type MenuScreen struct{ component.ContextOnly }

func (s *MenuScreen) RenderCtx(ctx context.Context) render.HTML {
	q := menuview.ParseQuery(render.RequestQuery(ctx))
	return ui.Stack(ui.StackConfig{Gap: ui.GapNone},
		ui.Themed(forestBand, ui.Container(ui.ContainerConfig{Width: ui.ContainerPage},
			html.Div(html.DivConfig{Class: MenuStyle.Head()},
				html.Heading(html.HeadingConfig{Level: 1, Class: MenuStyle.Title()}, text("The menu")),
				para(MenuStyle.Lede(), "Everything is vegan. Search by dish or ingredient. Sunday is buffet only."),
				menuview.Search(ctx, q, true),
			))),
		html.Div(html.DivConfig{Class: MenuStyle.Paper()}, ui.Container(ui.ContainerConfig{Width: ui.ContainerPage}, menuview.Results(ctx, q))),
	)
}
