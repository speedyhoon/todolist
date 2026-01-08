package todolist

import "time"

type Task struct {
	ID          uint64
	Name        string
	Description string
	Due         dateTime
	Updated     dateTime
	Created     dateTime
	Project     *Project
	Section     *Section
	Parent      uint64 // Project ID - for subtasks in different projects?
	Priority
	Labels    []Label
	Reminders []time.Time
	// Location	// Reminder when you reach a location.
	SubTasks  []Task
	Completed time.Time // When the task was completed. Handy for correcting when tasks were completed in the past.
	Done      bool      // If the task is complete or not
	Ignore    bool      // If the task was not completed in time or no longer needed. (hidden from the task list but isn't removed from calendar)
}

func (p *Project) AddTask(t Task) {
	t.Parent = p.ID
	t.Created = dateTime(time.Now())
	t.Updated = t.Created
	if time.Time(t.Due).IsZero() {
		t.Due = t.Created
	}
	p.Tasks = append(p.Tasks, t)
}
