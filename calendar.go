package todolist

import "net/http"

func calendar(w http.ResponseWriter, r *http.Request) {
	render(w, page{
		Title: "Calendar",
		Data: struct {
			Projects Projects
			Tasks    Tasks
		}{
			Projects: ProjectsGet(),
			Tasks:    TasksGet(),
		},
	})
}
