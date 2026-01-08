package todolist

import (
	"github.com/speedyhoon/clr"
	"github.com/speedyhoon/todolist/autoinc"
	"sort"
	"time"
)

type Projects []Project

func ProjectsGet() Projects {
	return dataProjects.Sort()
}

func (p Projects) Sort() Projects {
	sort.Slice(p, func(i, j int) bool {
		return p[i].SortOrder < p[j].SortOrder
	})
	return p
}

// TODO replace with a database call function.
var dataProjects = Projects{
	{Name: "Inbox", ID: autoinc.InboxID, Created: time.Now()},
	{ID: 1, Name: "Car", Color: clr.Gray.To16(), UnfinishedQty: 12, SortOrder: 1},
	{ID: 2, Name: "Health", Color: clr.MistyRose.To16(), UnfinishedQty: 23, SortOrder: 0},
	{ID: 3, Name: "House", Color: clr.Purple.To16(), UnfinishedQty: 5, SortOrder: 3},
	{ID: 4, Name: "<<empty>>", Color: clr.Red.To16(), UnfinishedQty: 0, SortOrder: 2},
}
