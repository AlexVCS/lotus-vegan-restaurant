package menu

import "testing"

func TestSplitNumber(t *testing.T) {
	for title, want := range map[string][2]string{
		"6B. Fresh Basil Rolls (2)": {"6B", "Fresh Basil Rolls (2)"},
		"1. Golden Rolls (4)":       {"1", "Golden Rolls (4)"},
		"White Rice":                {"", "White Rice"},
	} {
		if n, name := (Item{Title: title}).SplitNumber(); n != want[0] || name != want[1] {
			t.Errorf("SplitNumber(%q) = %q, %q", title, n, name)
		}
	}
}

func TestFilter(t *testing.T) {
	if got := Data.Filter("", "").Count(); got != Data.Count() {
		t.Errorf("an empty filter keeps %d of %d items", got, Data.Count())
	}
	has := func(m *Menu, title string) bool {
		for _, g := range m.Groups {
			for _, it := range g.Items {
				if it.Title == title {
					return true
				}
			}
		}
		return false
	}
	if m := Data.Filter("  BANH canh ", ""); !has(m, "24. Vietnamese Crab Tapioca Noodle Soup (Bánh Canh Cua)") {
		t.Error("a search ignores case and accents")
	}
	gf := Data.Filter("curry", "gf")
	if gf.Count() == 0 || has(gf, "69. Guru Curry") {
		t.Error("a dietary filter keeps only items carrying the mark")
	}
	for _, g := range gf.Groups {
		if len(g.Items) == 0 {
			t.Errorf("group %q is empty and should be dropped", g.Title)
		}
	}
	if n := Data.Filter("zzz", "").Count(); n != 0 {
		t.Errorf("nonsense matches %d items", n)
	}
}

func TestSlug(t *testing.T) {
	if got := (Item{Title: "30. King’s Garden Hot Pot (for 2)"}).Slug(); got != "kings-garden-hot-pot-for-2" {
		t.Errorf("Slug = %q", got)
	}
	seen := map[string]string{}
	for _, g := range Data.Groups {
		for _, it := range g.Items {
			slug := it.Slug()
			if slug == "" || seen[slug] != "" {
				t.Errorf("%q has slug %q, also of %q", it.Title, slug, seen[slug])
			}
			seen[slug] = it.Title
		}
	}
}
