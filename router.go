package todolist

import "net/http"

const (
	urlHome       = "/"
	urlCalendar   = "/calendar"
	urlInbox      = "/inbox"
	urlProject    = "/project"
	urlUpcoming   = "/upcoming"
	urlAddProject = "/projectInsert"
	urlSettings   = "/settings"
)

func init() {
	http.HandleFunc(urlCalendar, calendar)
	http.HandleFunc(urlInbox, inbox)
	http.HandleFunc(urlUpcoming, upcoming)
	http.HandleFunc(urlSettings, settings)
	get404(home)
}
