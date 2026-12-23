package site

import (
	"testing"

	"github.com/AlexVCS/lotus-vegan/internal/menu"
)

func TestMenuBlurbs(t *testing.T) {
	for _, g := range menu.Data.Groups {
		if menuBlurbs[g.Slug] == "" {
			t.Errorf("menu group %q has no blurb for the home page", g.Slug)
		}
	}
	if len(menuBlurbs) != len(menu.Data.Groups) {
		t.Errorf("%d blurbs for %d groups", len(menuBlurbs), len(menu.Data.Groups))
	}
}

// TestPlatesAreOnTheMenu holds every plate to the name of one dish on the
// menu, since its link goes to that dish.
func TestPlatesAreOnTheMenu(t *testing.T) {
	for _, p := range plates {
		if _, ok := menu.Data.Find(p.Name); !ok {
			t.Errorf("no dish, or more than one, is named %q", p.Name)
		}
	}
}
