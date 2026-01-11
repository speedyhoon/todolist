package todolist

import "net/http"

func inbox(w http.ResponseWriter, r *http.Request) {
	render(w, page{
		Title: "Inbox",
		Data: struct {
			Projects Projects
			Tasks    Tasks
		}{
			Projects: ProjectsGet(),
			Tasks:    TasksGet(),
		},
	})
}
