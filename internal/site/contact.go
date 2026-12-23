package site

import (
	"context"
	"time"

	"github.com/DonaldMurillo/gofastr/core-ui/component"
	"github.com/DonaldMurillo/gofastr/core-ui/html"
	"github.com/DonaldMurillo/gofastr/core/render"
	ui "github.com/DonaldMurillo/gofastr/framework/ui"
	"github.com/DonaldMurillo/gofastr/framework/uihost"
)

// ContactScreen is the contact page: the phones, the address and the
// hours. There is no online form: nothing would receive the message.
type ContactScreen struct{ component.ContextOnly }

// ScreenSEO names the page where its link is shared.
func (s *ContactScreen) ScreenSEO(context.Context) uihost.SEO {
	return uihost.SEO{OG: &uihost.OG{Title: "Contact · Lotus Vegan Restaurant",
		Description: "Phone numbers, address and hours for Lotus Vegan in Pinellas Park, Florida."}}
}

func (s *ContactScreen) RenderCtx(ctx context.Context) render.HTML {
	return ui.Themed(limeBand, page(
		html.Div(html.DivConfig{Class: ContactStyle.Layout()},
			html.Div(html.DivConfig{Class: ContactStyle.Call()},
				statusPill(time.Now()),
				ui.Hero(ui.HeroConfig{
					Title:    "Give us a call",
					Subtitle: "Call either number for pickup or questions about allergies.",
				}),
				callLinks(),
			),
			html.Div(html.DivConfig{Class: ContactStyle.Facts()},
				html.Heading(html.HeadingConfig{Level: 2, Class: ContactStyle.Heading()}, text("Hours")),
				hoursTable(),
				html.Heading(html.HeadingConfig{Level: 2, Class: ContactStyle.Heading()}, text("Address")),
				html.Paragraph(html.TextConfig{Class: ContactStyle.Address()}, text("6575 Park Blvd N"), html.BR(), text("Pinellas Park, FL 33781")),
				ui.Cluster(ui.ClusterConfig{Gap: ui.GapMD}, directions(ui.ButtonSecondary)),
			),
		)))
}
