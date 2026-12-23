package site

import (
	"strings"
	"testing"
	"time"
)

func TestOpenStatus(t *testing.T) {
	// 2026-12-21 is a Monday.
	at := func(day, hour, min int) time.Time {
		return time.Date(2026, time.December, day, hour, min, 0, 0, restaurantZone)
	}
	for _, c := range []struct {
		now  time.Time
		want string
		open bool
	}{
		{at(21, 10, 59), "Opens today at 11am", false},
		{at(21, 11, 0), "Open now until 9pm", true},
		{at(21, 20, 14), "Open now until 9pm", true},
		{at(21, 20, 15), "Open until 9pm. Dine-in closed.", true},
		{at(21, 20, 59), "Open until 9pm. Dine-in closed.", true},
		{at(21, 21, 0), "Closed now. Opens tomorrow at 11am", false},
		{at(26, 19, 59), "Open now until 8pm", true},
		{at(26, 20, 0), "Closed now. Buffet opens tomorrow at 12pm", false},
		{at(27, 9, 0), "Buffet opens today at 12pm", false},
		{at(27, 12, 0), "Buffet open now until 5pm", true},
		{at(27, 17, 0), "Closed now. Opens tomorrow at 11am", false},
		// The server's own zone does not matter: 01:00 UTC Tuesday is
		// 8pm Monday in Pinellas Park.
		{time.Date(2026, time.December, 22, 1, 0, 0, 0, time.UTC), "Open now until 9pm", true},
	} {
		got, open := openStatus(c.now)
		if got != c.want || open != c.open {
			t.Errorf("openStatus(%s) = %q, %v; want %q, %v", c.now, got, open, c.want, c.open)
		}
	}
}

func TestHoursRowsMatchTheWeek(t *testing.T) {
	for i, days := range [][]time.Weekday{
		{time.Monday, time.Tuesday, time.Wednesday, time.Thursday, time.Friday}, {time.Saturday}, {time.Sunday},
	} {
		for _, d := range days {
			want := clock(week[d].Open) + "–" + clock(week[d].Close)
			if hoursRows[i].Hours != want {
				t.Errorf("%s: the table says %q, the week says %q", d, hoursRows[i].Hours, want)
			}
			if week[d].Buffet != strings.Contains(hoursRows[i].Note, "Buffet") {
				t.Errorf("%s: buffet note does not match the week", d)
			}
		}
	}
}
