package todolist

import "errors"

var (
	ErrInsert       = errors.New("insert failed")
	ErrLabelID      = errors.New("invalid label ID")
	ErrNotFound     = errors.New("no document found")
	ErrProjectID    = errors.New("invalid project ID")
	ErrSectionID    = errors.New("invalid section ID")
	ErrTableMissing = errors.New("database table missing")
	ErrTaskID       = errors.New("invalid task ID")
)
