package todolist

import "time"

const (
	shortDate    = "Jan 2"
	longDate     = "Jan 2 2006"
	upcomingDate = "/2006-01-02"
)

type dateTime time.Time

func (d dateTime) String() string {
	if time.Time(d).Year() == time.Now().Year() { // TODO should this be cached and periodically updated? var thisYear = time.Now().Year()
		return time.Time(d).Format(shortDate)
	}
	var x dateTime
	if d == x {
		return ""
	}
	return time.Time(d).Format(longDate)
}

func (d dateTime) UpcomingURL() string {
	return urlUpcoming + time.Time(d).Format(upcomingDate)
}
