package main

import (
	"html"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/AlexVCS/lotus-vegan/internal/menu"
)

func get(t *testing.T, srv *httptest.Server, path string) (int, string) {
	t.Helper()
	res, err := http.Get(srv.URL + path)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return res.StatusCode, string(body)
}

// TestRoutes checks the pages and static files. /healthz is registered by
// App.Start, so it is checked against the running server, not here.
func TestRoutes(t *testing.T) {
	srv := httptest.NewServer(buildApp().Router())
	defer srv.Close()

	for path, want := range map[string]string{
		"/":                             "Food with peace at heart.",
		"/menu":                         "The menu",
		"/contact":                      "Give us a call",
		"/assets/avocado-salad.jpg":     "",
		"/assets/dm-sans-regular.woff2": "",
		"/favicon.ico":                  "",
		"/favicon.svg":                  "<svg",
		"/lotus.js":                     "gofastr.colorScheme",
	} {
		code, body := get(t, srv, path)
		if code != http.StatusOK {
			t.Errorf("GET %s = %d, want 200", path, code)
			continue
		}
		if want != "" && !strings.Contains(body, want) {
			t.Errorf("GET %s: body missing %q", path, want)
		}
	}
}

// TestEveryMenuItemRenders holds the menu page to the menu data: every
// item's number, name, prices, description and kinds is on /menu.
func TestEveryMenuItemRenders(t *testing.T) {
	srv := httptest.NewServer(buildApp().Router())
	defer srv.Close()

	_, body := get(t, srv, "/menu")
	body = html.UnescapeString(body)
	for _, g := range menu.Data.Groups {
		if !strings.Contains(body, g.Title) || !strings.Contains(body, g.Note) {
			t.Errorf("group %q or its note is missing", g.Title)
		}
		for _, it := range g.Items {
			number, name := it.SplitNumber()
			wants := append([]string{name, it.Description}, strings.Split(it.Price, " / ")...)
			if number != "" {
				wants = append(wants, ">"+number+"</span> "+name+"<")
			}
			for _, k := range it.Kinds {
				wants = append(wants, k.Name+"</strong>: "+k.Ingredients)
			}
			for _, want := range wants {
				if !strings.Contains(body, want) {
					t.Errorf("%q: %q missing", it.Title, want)
				}
			}
		}
	}
	if !strings.Contains(body, menu.Data.AllergyNote.Text) {
		t.Error("allergy note missing")
	}
}

// TestMenuSearch drives the search and the dietary filter as plain GETs,
// the way they work without JavaScript.
func TestMenuSearch(t *testing.T) {
	srv := httptest.NewServer(buildApp().Router())
	defer srv.Close()

	_, body := get(t, srv, "/menu?q=curry&diet=gf")
	body = html.UnescapeString(body)
	if !strings.Contains(body, "Fresh Chickpea Curry") || strings.Contains(body, "Guru Curry") {
		t.Error("the search should keep gluten-free curries only")
	}
	if !strings.Contains(body, menu.Data.AllergyNote.Text) {
		t.Error("a filtered menu must still show the allergy note")
	}
	_, body = get(t, srv, "/menu?q=%3Cscript%3Exx")
	if strings.Contains(body, "<script>xx") {
		t.Error("the search words must be escaped")
	}
	if !strings.Contains(body, "Show the full menu") {
		t.Error("an empty result should offer the full menu")
	}
}

// TestMenuSearchAsYouType covers the two fragments the search field loads.
func TestMenuSearchAsYouType(t *testing.T) {
	srv := httptest.NewServer(buildApp().Router())
	defer srv.Close()

	code, body := get(t, srv, "/menu/results?diet=gf&q=curry")
	if code != http.StatusOK || !strings.Contains(body, "Fresh Chickpea Curry") || strings.Contains(body, "Guru Curry") {
		t.Errorf("results should keep the dietary choice (status %d)", code)
	}
	if strings.Contains(body, "<html") {
		t.Error("results should be a fragment, not a page")
	}
	_, body = get(t, srv, "/menu/preview?q=curry")
	if n := strings.Count(body, "<li"); n != 5 || !strings.Contains(body, "See all") {
		t.Errorf("preview lists %d dishes, want 5 and a link to the rest", n)
	}
	if guru, soup := strings.Index(body, "Guru Curry"), strings.Index(body, "Golden Soup"); guru < 0 || (soup >= 0 && soup < guru) {
		t.Error("dishes named for the search should come first")
	}
	if _, body = get(t, srv, "/menu/preview?q=%20"); body != "" {
		t.Errorf("an empty search should show nothing, got %q", body)
	}
	if _, body = get(t, srv, "/menu/preview?q=%3Cscript%3Exx"); strings.Contains(body, "<script>xx") {
		t.Error("the search words must be escaped")
	}
}

// TestHomeBuffet holds the home page to the flyer's facts.
func TestHomeBuffet(t *testing.T) {
	srv := httptest.NewServer(buildApp().Router())
	defer srv.Close()
	_, body := get(t, srv, "/")
	for _, want := range []string{"$24.99", "$14.99", "every Sunday", "12pm–5pm", `id="buffet"`} {
		if !strings.Contains(body, want) {
			t.Errorf("home page missing %q", want)
		}
	}
}

// TestContactPage holds the contact page to what it can deliver: there is
// no online form (nothing would receive the message), so the page offers
// the pickup phones and the old form endpoint no longer answers a POST
// with a success redirect.
func TestContactPage(t *testing.T) {
	srv := httptest.NewServer(buildApp().Router())
	defer srv.Close()

	code, body := get(t, srv, "/contact")
	if code != http.StatusOK {
		t.Fatalf("GET /contact = %d, want 200", code)
	}
	body = html.UnescapeString(body)
	for _, want := range []string{
		`href="tel:+17275491688"`,
		`href="tel:+17275440103"`,
		"6575 Park Blvd N",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("/contact: body missing %q", want)
		}
	}
	for _, unwanted := range []string{"<form", "/contact/send", "Message sent"} {
		if strings.Contains(body, unwanted) {
			t.Errorf("/contact: body still has %q", unwanted)
		}
	}

	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.PostForm(srv.URL+"/contact/send", url.Values{"first_name": {"Ada"}, "last_name": {"L"}, "email": {"ada@example.com"}, "message": {"Hi"}})
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode < 400 {
		t.Errorf("POST /contact/send = %d, want an error status", res.StatusCode)
	}
}

// TestPlateLinksLand holds every dish the home page links to to a place on
// the menu page.
func TestPlateLinksLand(t *testing.T) {
	srv := httptest.NewServer(buildApp().Router())
	defer srv.Close()

	_, home := get(t, srv, "/")
	_, menuPage := get(t, srv, "/menu")
	links := strings.Split(home, `href="/menu#dish-`)[1:]
	if len(links) != 7 {
		t.Errorf("%d links to dishes, want 7", len(links))
	}
	for _, l := range links {
		id, _, _ := strings.Cut(l, `"`)
		if !strings.Contains(menuPage, `id="dish-`+id+`"`) {
			t.Errorf("no dish %q on the menu page", id)
		}
	}
}

// TestOldAddresses holds the file addresses of the site before
// this one to the pages that replaced them.
func TestOldAddresses(t *testing.T) {
	srv := httptest.NewServer(buildApp().Router())
	defer srv.Close()
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

	for path, want := range map[string]string{
		"/index.html":         "/",
		"/menu/":              "/menu",
		"/menu/?q=pho":        "/menu?q=pho",
		"/menu/index.html":    "/menu",
		"/contact/":           "/contact",
		"/contact/index.html": "/contact",
	} {
		res, err := client.Get(srv.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if got := res.Header.Get("Location"); res.StatusCode != http.StatusMovedPermanently || got != want {
			t.Errorf("GET %s = %d to %q, want 301 to %q", path, res.StatusCode, got, want)
		}
	}
	if code, _ := get(t, srv, "/menu/nope"); code != http.StatusNotFound {
		t.Errorf("GET /menu/nope = %d, want 404", code)
	}
}

// TestSharedLinksNameTheirPage checks the title a shared link shows.
func TestSharedLinksNameTheirPage(t *testing.T) {
	srv := httptest.NewServer(buildApp().Router())
	defer srv.Close()

	for path, title := range map[string]string{
		"/":        "Lotus Vegan Restaurant",
		"/menu":    "Menu · Lotus Vegan Restaurant",
		"/contact": "Contact · Lotus Vegan Restaurant",
	} {
		_, body := get(t, srv, path)
		if n := strings.Count(body, `property="og:title"`); n != 1 || !strings.Contains(body, `content="`+title+`"`) {
			t.Errorf("GET %s: %d og:title tags, want one reading %q", path, n, title)
		}
	}
}
