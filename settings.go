package todolist

//var HomePage string = select either: urlUpcoming, urlInbox, urlOverdue, or urlProject/ID.

import "net/http"

func settings(w http.ResponseWriter, r *http.Request) {
	render(w, page{
		Title: "Settings",
		Data: struct {
			Projects Projects
			Tasks    Tasks
		}{
			Projects: ProjectsGet(),
			Tasks:    TasksGet(),
		},
	})
}
