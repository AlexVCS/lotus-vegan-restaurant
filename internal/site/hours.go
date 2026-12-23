package site

import (
	"fmt"
	"time"

	// The container image has no zoneinfo; embed it so the restaurant's
	// clock is right wherever the site runs.
	_ "time/tzdata"
)

// restaurantZone is the restaurant's clock: Pinellas Park, Florida.
var restaurantZone = func() *time.Location {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		panic(err)
	}
	return loc
}()

// service is one day's opening, in hours on the 24-hour clock.
type service struct {
	Open, Close int
	Buffet      bool
}

// week is the restaurant's opening hours. hoursRows is the same table in
// words; TestHoursRowsMatchTheWeek keeps the two together.
var week = map[time.Weekday]service{
	time.Monday:    {Open: 11, Close: 21},
	time.Tuesday:   {Open: 11, Close: 21},
	time.Wednesday: {Open: 11, Close: 21},
	time.Thursday:  {Open: 11, Close: 21},
	time.Friday:    {Open: 11, Close: 21},
	time.Saturday:  {Open: 11, Close: 20},
	time.Sunday:    {Open: 12, Close: 17, Buffet: true},
}

// The last dine-in seating, Monday to Friday: 8:15pm.
const lastDineInHour, lastDineInMinute = 20, 15

// hoursRow is one line of the hours table.
type hoursRow struct{ Days, Hours, Note string }

var hoursRows = []hoursRow{
	{Days: "Monday to Friday", Hours: "11am–9pm", Note: "Last dine-in 8:15pm"},
	{Days: "Saturday", Hours: "11am–8pm"},
	{Days: "Sunday", Hours: "12pm–5pm", Note: "Buffet only"},
}

func clock(hour int) string {
	switch {
	case hour == 12:
		return "12pm"
	case hour > 12:
		return fmt.Sprintf("%dpm", hour-12)
	default:
		return fmt.Sprintf("%dam", hour)
	}
}

// openStatus says, in one line, whether the restaurant is open at now by
// its posted hours. It does not know about holidays.
func openStatus(now time.Time) (label string, open bool) {
	now = now.In(restaurantZone)
	today := week[now.Weekday()]
	weekday := now.Weekday() != time.Saturday && !today.Buffet
	switch h := now.Hour(); {
	case h < today.Open && today.Buffet:
		return "Buffet opens today at " + clock(today.Open), false
	case h < today.Open:
		return "Opens today at " + clock(today.Open), false
	case h < today.Close && today.Buffet:
		return "Buffet open now until " + clock(today.Close), true
	case h < today.Close && weekday && (h > lastDineInHour || h == lastDineInHour && now.Minute() >= lastDineInMinute):
		return "Open until " + clock(today.Close) + ". Dine-in closed.", true
	case h < today.Close:
		return "Open now until " + clock(today.Close), true
	}
	next := week[(now.Weekday()+1)%7]
	if next.Buffet {
		return "Closed now. Buffet opens tomorrow at " + clock(next.Open), false
	}
	return "Closed now. Opens tomorrow at " + clock(next.Open), false
}
