package layout

import (
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/a-h/templ"
)

// DateLayout is how a day is written in a URL and in the calendar:
// YYYY-MM-DD.
const DateLayout = "2006-01-02"

// DateNav is the date navigation of a daily or weekly page:
//
//	[‹] [calendar] [›] [Today] [Random]
//
// Today is always there, so nothing moves. It is off on today's page. Each
// empty URL turns its button off.
type DateNav struct {
	// Label is the text of the calendar button, such as "Dec 3, 2026" or
	// "Week 48".
	Label string
	// Prev and Next are the URLs of the days or weeks either side.
	Prev, Next string
	// Today is the URL of today's page. IsToday turns the button off.
	Today   string
	IsToday bool
	// TodayLabel is the text of the Today button, such as "This week". The
	// default is "Today".
	TodayLabel string
	// Random is the URL or the action of a random day. RandomAttrs are more
	// attributes of its button, such as a Datastar action. It is optional.
	Random      string
	RandomAttrs templ.Attributes
	// RandomLabel is the name of the Random button, such as "Random week".
	// The default is "Random".
	RandomLabel string
	// Calendar is the month that the calendar button opens.
	Calendar Calendar
	// Legend tells what the status colors of the calendar mean. It is
	// optional.
	Legend []Legend
}

// Legend is one status color of the calendar, such as {"won", "Found"}.
type Legend struct {
	// Status is the word of the status hook, such as "won".
	Status string
	// Label is the text next to the color.
	Label string
}

// todayLabel returns the text of the Today button.
func (n DateNav) todayLabel() string {
	if n.TodayLabel == "" {
		return "Today"
	}

	return n.TodayLabel
}

// randomLabel returns the name of the Random button.
func (n DateNav) randomLabel() string {
	if n.RandomLabel == "" {
		return "Random"
	}

	return n.RandomLabel
}

// Calendar is one month of the day picker. Build it with NewCalendar.
type Calendar struct {
	// ID is the id of the calendar element. The default is "mk-calendar".
	ID    string
	Year  int
	Month time.Month
	// Selected is the day of the page, or zero.
	Selected time.Time
	Today    time.Time
	// WeekStart is the first day of each row. The default is Sunday.
	WeekStart time.Weekday
	// Span is the number of days that Selected marks, such as 7 for a week.
	// The default is 1.
	Span int
	// Weeks are the rows of the month, from WeekStart.
	Weeks [][7]Day
	// Prev and Next are the URLs that give the months either side as HTML,
	// or "" at the ends of the range.
	Prev, Next string
}

// Day is one cell of a calendar.
type Day struct {
	Date time.Time
	// Blank is a cell outside the month.
	Blank bool
	// Disabled is a day outside the range of the calendar.
	Disabled bool
	// URL is the page of the day.
	URL string
}

// ID returns the day as YYYY-MM-DD. The calendar script gives it to the
// status hook of the site.
func (d Day) ID() string { return d.Date.Format(DateLayout) }

// CalendarHooks are the parts of a calendar that differ between the sites.
type CalendarHooks struct {
	// First and Last are the first and the last day that the calendar
	// offers. Last is usually today.
	First, Last time.Time
	// DayURL returns the page of a day, such as "/d/2026-12-03", or the
	// page of the week of the day.
	DayURL func(day time.Time) string
	// MonthURL returns the URL that gives one month of the calendar as HTML.
	// The calendar script fetches it for the month buttons.
	MonthURL func(year int, month time.Month, selected time.Time) string
	// WeekStart is the first day of each row, such as time.Monday for a
	// site with weeks from Monday. The default is Sunday.
	WeekStart time.Weekday
	// Span is the number of days from the selected day that the calendar
	// marks, such as 7 for a weekly page. The default is 1.
	Span int
}

// NewCalendar returns the calendar of a month, clamped to the months from
// h.First to h.Last. today marks the current day.
func NewCalendar(
	year int,
	month time.Month,
	selected, today time.Time,
	h CalendarHooks,
) Calendar {
	first := monthIndex(h.First.Year(), h.First.Month())
	last := monthIndex(h.Last.Year(), h.Last.Month())
	i := min(last, max(first, monthIndex(year, month)))
	year, month = i/12, time.Month(i%12+1)

	c := Calendar{
		Year: year, Month: month, Selected: selected, Today: today,
		WeekStart: h.WeekStart, Span: h.Span,
	}

	if i > first && h.MonthURL != nil {
		c.Prev = h.MonthURL(year, month-1, selected)
	}

	if i < last && h.MonthURL != nil {
		c.Next = h.MonthURL(year, month+1, selected)
	}

	day := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)

	var week [7]Day

	for d := range c.column(day) {
		week[d] = Day{Blank: true}
	}

	for ; day.Month() == month; day = day.AddDate(0, 0, 1) {
		col := c.column(day)
		d := Day{Date: day, Disabled: day.Before(h.First) || day.After(h.Last)}

		if !d.Disabled && h.DayURL != nil {
			d.URL = h.DayURL(day)
		}

		week[col] = d

		if col == 6 {
			c.Weeks = append(c.Weeks, week)
			week = [7]Day{}
		}
	}

	if col := c.column(day); col != 0 {
		for d := col; d < 7; d++ {
			week[d] = Day{Blank: true}
		}

		c.Weeks = append(c.Weeks, week)
	}

	return c
}

// column returns the column of a day: 0 for the first day of the week.
func (c Calendar) column(day time.Time) int {
	return (int(day.Weekday()) - int(c.WeekStart) + 7) % 7
}

// CalendarFor returns the calendar of the month of day, or of the month of
// today if day is zero.
func CalendarFor(day, today time.Time, h CalendarHooks) Calendar {
	show := today
	if !day.IsZero() {
		show = day
	}

	return NewCalendar(show.Year(), show.Month(), day, today, h)
}

// ParseMonth reads a "2006-01" month. ok is false for anything else.
func ParseMonth(s string) (year int, month time.Month, ok bool) {
	t, err := time.Parse("2006-01", s)
	if err != nil {
		return 0, 0, false
	}

	return t.Year(), t.Month(), true
}

// MonthParam returns a month as "2006-01". month can be 0 or 13: it is
// normalized.
func MonthParam(year int, month time.Month) string {
	return time.Date(year, month, 1, 0, 0, 0, 0, time.UTC).Format("2006-01")
}

// monthIndex counts months from year 0, so two months compare as integers.
func monthIndex(year int, month time.Month) int { return year*12 + int(month) - 1 }

// id returns the id of the calendar element.
func (c Calendar) id() string {
	if c.ID == "" {
		return "mk-calendar"
	}

	return c.ID
}

// title returns the month and the year, such as "December 2026".
func (c Calendar) title() string { return fmt.Sprintf("%s %d", c.Month, c.Year) }

// weekdays are the labels of the weekdays, from Sunday.
var weekdays = [7]string{"S", "M", "T", "W", "T", "F", "S"}

// labels returns the labels of the calendar columns, from WeekStart.
func (c Calendar) labels() [7]string {
	var out [7]string
	for i := range out {
		out[i] = weekdays[(int(c.WeekStart)+i)%7]
	}

	return out
}

// selected reports whether the calendar marks day as selected.
func (c Calendar) selected(day time.Time) bool {
	if c.Selected.IsZero() || day.Before(c.Selected) {
		return false
	}

	return day.Before(c.Selected.AddDate(0, 0, max(c.Span, 1)))
}

// dayClass returns the classes of a day cell.
func (c Calendar) dayClass(d Day) string {
	cls := "mk-day"
	if c.selected(d.Date) {
		cls += " mk-selected"
	}

	if d.Date.Equal(c.Today) {
		cls += " mk-today"
	}

	return cls
}

// MonthHandler serves one month of a calendar as HTML, for the month
// buttons of CalendarMonth. It reads ?month=2006-01 and the optional
// ?day=2006-01-02 of the selected day. hooks and today give the range and
// the current day of the reader.
//
//	mux.Handle("GET /calendar", layout.MonthHandler(hooks, today))
func MonthHandler(
	hooks func(r *http.Request) CalendarHooks,
	today func(r *http.Request) time.Time,
) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		year, month, ok := ParseMonth(r.URL.Query().Get("month"))
		if !ok {
			http.Error(w, "bad month", http.StatusBadRequest)

			return
		}

		var selected time.Time
		if d := r.URL.Query().Get("day"); d != "" {
			t, err := time.Parse(DateLayout, d)
			if err != nil {
				http.Error(w, "bad day", http.StatusBadRequest)

				return
			}

			selected = t
		}

		c := NewCalendar(year, month, selected, today(r), hooks(r))
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")

		if err := CalendarMonth(c).Render(r.Context(), w); err != nil {
			slog.Warn("render a calendar month", "error", err)
		}
	})
}
