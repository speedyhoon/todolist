package todolist

import "time"

type Tasks []Task

func TasksGet() Tasks {
	return Tasks{
		{ID: 0, Name: "Fix the heater", Due: dateTime(time.Date(2026, time.April, 20, 0, 0, 0, 0, time.UTC))}, //Priority: 0,
		//Project:

		{ID: 1, Name: "Mow lawn", //Due: dateTime(time.Date(2026, time.April, 10, 0, 0, 0, 0, time.UTC)),
			Priority: 3,
			//Project:
		},
		{ID: 2, Name: "Chimney sweep", Due: dateTime(time.Date(2026, time.May, 2, 0, 0, 0, 0, time.UTC)),
			Priority: 9,
			Project:  &ProjectsGet()[2],
		},
		{ID: 3, Name: "Engine oil change", //Due: dateTime(time.Date(2026, time.January, 20, 0, 0, 0, 0, time.UTC)),
			Priority: 5,
			Project:  &ProjectsGet()[0],
		},
	}
}

func GetTasksUncompleted() Tasks {
	return nil
}
