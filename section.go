package todolist

import (
	"github.com/speedyhoon/clr"
	"github.com/speedyhoon/todolist/autoinc"
)

type Section struct {
	Id      uint64
	Name    string
	Color   clr.C16
	Project *Project
	Order   uint64
}

func AddSection(projectId uint64, section Section) (sectionId uint64, _ error) {
	if !autoinc.IsValidProject(projectId) {
		return 0, ErrProjectID
	}
	// TODO DB mutex write lock
	p, err := ProjectById(projectId)
	if err != nil {
		return 0, ErrProjectID
	}

	return p.sectionInsert(section)
	// TODO save section autoInc
	// TODO DB mutex write unlock
}
