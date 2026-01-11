package todolist

import "net/http"

func GetUpcoming() Tasks {
	return nil
}

func upcoming(w http.ResponseWriter, r *http.Request) {
	render(w, page{
		Title: "Upcoming",
		Data: struct {
			Projects Projects
			Tasks    Tasks
		}{
			Projects: ProjectsGet(),
			Tasks:    TasksGet(),
		},
	})
}
