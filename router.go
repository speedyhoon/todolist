package todolist

import "net/http"

const (
	urlHome       = "/"
	urlInbox      = "/inbox"
	urlProject    = "/project"
	urlUpcoming   = "/upcoming"
	urlAddProject = "/projectInsert"
)

func init() {
	http.HandleFunc(urlInbox, inbox)
	http.HandleFunc(urlUpcoming, upcoming)
	get404(home)
}
