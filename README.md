# Lotus Vegan Restaurant

A website for Lotus Vegan Restaurant in Pinellas Park, Florida. Built in Go with [GoFastr](https://github.com/DonaldMurillo/gofastr) v0.102 and its UI system, using the restaurant's own menu content and photography.

Live site: [lotus-vegan.onrender.com](https://lotus-vegan.onrender.com/)

## Run locally

Requires **Go 1.27** or newer (`go.mod` asks for 1.27.5; with the default `GOTOOLCHAIN=auto`, an older Go downloads it automatically). GoFastr v0.102.0 requires Go 1.27.5.

This command requires the [GoFastr CLI](https://github.com/DonaldMurillo/gofastr#quickstart) to be installed.

```bash
gofastr dev
```

The development server automatically reloads when Go, JavaScript, CSS, or HTML files change.

Alternatively, run the project without the GoFastr CLI:

```bash
go run .
```

Open <http://localhost:8080>.

The standalone menu is available at <http://localhost:8080/menu> and the contact page at <http://localhost:8080/contact>.

## How it's built

- Pages are GoFastr screens rendered by the UI host (`internal/site`), composed from `framework/ui` components, including `Hero`, `Section`, `AnchoredRail` (the menu's category rail, a bar on phones), `SearchInput`, `SegmentedLinks`, `StatusPill`, `Callout`, `ThemeToggle` and `BackToTop`.
- The header and footer are owned packages (`internal/siteheader`, `internal/sitefooter`) generated with `gofastr generate package` and extended for Lotus.
- The Lotus brand is a GoFastr theme (`internal/theme`): light and dark palettes, DM Sans for text and Phudu (a Vietnamese sign-lettering face, OFL) for headings, the lime/pink/gold/forest page bands, and brand tokens in `brand.tokens.css`. Dark mode uses GoFastr's `data-color-scheme` attribute and the `gofastr.colorScheme` saved preference.
- Owned style sheets (`*.style.css`) cover the few things the kit doesn't draw. After editing one, or a `*.tokens.css`, run `gofastr gen styles`.
- Opening hours live in `internal/site/hours.go`; the "Open now" line is worked out from them in Florida time and does not know about holidays. Buffet prices and phone numbers are in `internal/site/content.go`.
- The menu lives in `menu.json`. After editing it, run `go generate ./...` to regenerate `internal/menu/data.gen.go`.
- Photos, fonts and favicons are served from `public/`.
