package menu

import (
	"regexp"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

var numberPattern = regexp.MustCompile(`^(\d+[A-Z]?)\. (.+)$`)

// SplitNumber splits an item's title into the number customers order by
// and its name: "6B. Fresh Basil Rolls (2)" is "6B" and "Fresh Basil
// Rolls (2)". An unnumbered title has no number.
func (it Item) SplitNumber() (number, name string) {
	if m := numberPattern.FindStringSubmatch(it.Title); m != nil {
		return m[1], m[2]
	}
	return "", it.Title
}

// Count is the number of items on the menu.
func (m *Menu) Count() int {
	n := 0
	for _, g := range m.Groups {
		n += len(g.Items)
	}
	return n
}

// Filter returns the groups and items that match every word of query and
// carry the dietary mark (empty matches all). A word matches anywhere in
// the item's text or its group's title, ignoring case and accents, so
// "banh" finds "Bánh". Groups left with no items are dropped.
func (m *Menu) Filter(query, dietary string) *Menu {
	words := strings.Fields(fold(query))
	out := &Menu{AllergyNote: m.AllergyNote}
	for _, g := range m.Groups {
		kept := g
		kept.Items = nil
		for _, it := range g.Items {
			if dietary != "" && !slices.Contains(it.Dietary, dietary) {
				continue
			}
			parts := []string{g.Title, it.Title, it.Description}
			for _, k := range it.Kinds {
				parts = append(parts, k.Name, k.Ingredients)
			}
			text := fold(strings.Join(parts, " "))
			if !slices.ContainsFunc(words, func(w string) bool { return !strings.Contains(text, w) }) {
				kept.Items = append(kept.Items, it)
			}
		}
		if len(kept.Items) > 0 {
			out.Groups = append(out.Groups, kept)
		}
	}
	return out
}

// Named reports whether every word of query is in the item's title.
func (it Item) Named(query string) bool {
	title := fold(it.Title)
	return !slices.ContainsFunc(strings.Fields(fold(query)), func(w string) bool { return !strings.Contains(title, w) })
}

// Find returns the one item whose title has every word of name. It reports
// false when no item does, or more than one.
func (m *Menu) Find(name string) (Item, bool) {
	var found []Item
	for _, g := range m.Groups {
		for _, it := range g.Items {
			if it.Named(name) {
				found = append(found, it)
			}
		}
	}
	if len(found) != 1 {
		return Item{}, false
	}
	return found[0], true
}

var slugGap = regexp.MustCompile(`[^a-z0-9]+`)

// Slug is the item's name as an address: "30. King’s Garden Hot Pot (for
// 2)" is "kings-garden-hot-pot-for-2". The order number stays out, so
// renumbering the menu keeps links to a dish working.
func (it Item) Slug() string {
	_, name := it.SplitNumber()
	return strings.Trim(slugGap.ReplaceAllString(strings.ReplaceAll(fold(name), "'", ""), "-"), "-")
}

// fold lower-cases s and drops its accents.
func fold(s string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Mn, r) {
			return -1
		}
		return r
	}, norm.NFD.String(strings.ToLower(s)))
	return strings.NewReplacer("đ", "d", "’", "'").Replace(s)
}
