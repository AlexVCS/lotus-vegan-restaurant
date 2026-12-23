package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
	"net/url"
	"os"

	"github.com/DonaldMurillo/gofastr/framework"
	"github.com/DonaldMurillo/gofastr/framework/uihost"

	"github.com/AlexVCS/lotus-vegan/internal/menuview"
	"github.com/AlexVCS/lotus-vegan/internal/site"
)

//go:generate go run ./cmd/genmenu
//go:embed public
var siteFiles embed.FS

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	app := buildApp()
	log.Printf("Lotus Vegan is serving on :%s", port)
	if err := app.Start(":" + port); err != nil {
		log.Fatal(err)
	}
}

// proxies are the private networks Render's HTTPS proxy connects from. Only
// a peer listed here may say a request came in over HTTPS, which HSTS and
// Secure cookies depend on.
var proxies = []string{
	"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "100.64.0.0/10",
	"127.0.0.0/8", "::1/128", "fc00::/7",
}

// buildApp wires the site into a framework app without binding a port,
// so tests can drive it in-process.
func buildApp() *framework.App {
	public, err := fs.Sub(siteFiles, "public")
	if err != nil {
		log.Fatal(err)
	}

	// The pages render through GoFastr's UI host; files under public/
	// (photos, fonts, favicons, lotus.js) are served by the host's static
	// fallback before page rendering, so /assets/* keeps its URLs.
	host := uihost.New(site.New(), site.HostOptions()...)
	host.SetStaticFS(public)

	app := framework.NewApp(
		framework.WithConfig(framework.AppConfig{Name: "lotus-vegan", TrustedProxies: proxies}),
	)
	// The UI host answers /favicon.ico with 204 unless it generates the
	// icons itself (WithAppIcon); the site ships its own multi-size .ico,
	// so it gets an explicit route.
	app.Router().Get("/favicon.ico", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, public, "favicon.ico")
	}))
	app.Router().Get(menuview.ResultsPath, http.HandlerFunc(menuview.ServeResults))
	app.Router().Get(menuview.PreviewPath, http.HandlerFunc(menuview.ServePreview))
	app.Use(oldAddresses)
	app.Use(host.RouteMatchMiddleware())
	app.Mount(host)
	return app
}

// oldPages are the file addresses of the site before this one, and the pages
// that replaced them.
var oldPages = map[string]string{
	"/index.html":         "/",
	"/menu/":              "/menu",
	"/menu/index.html":    "/menu",
	"/contact/":           "/contact",
	"/contact/index.html": "/contact",
}

// oldAddresses redirects oldPages, so links and bookmarks keep working. It
// runs before routing: the router takes "/menu/" and "/menu" for one route.
func oldAddresses(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if page, ok := oldPages[r.URL.Path]; ok {
			to := url.URL{Path: page, RawQuery: r.URL.RawQuery}
			http.Redirect(w, r, to.String(), http.StatusMovedPermanently)
			return
		}
		next.ServeHTTP(w, r)
	})
}
