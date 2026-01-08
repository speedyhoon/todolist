package todolist

import (
	"net/http"
)

func home(w http.ResponseWriter, r *http.Request) {
	render(w, page{
		Title: "Home",
		Data: struct {
			Projects []Project
			Tasks    []Task
		}{
			Projects: ProjectsGet(),
			Tasks:    TasksGet(),
		},
	})
}
