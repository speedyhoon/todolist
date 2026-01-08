package todolist

type Priority int8

const (
	VeryLow Priority = iota - 2
	Low
	Normal
	Medium
	MediumHigh
	High
	VeryHigh
	Urgent
	Critical
)

// SetPriority validates the priority value is correct.
func (t *Task) SetPriority(p Priority) {
	if p >= Critical {
		t.Priority = Critical
		return
	}
	if p <= VeryLow {
		t.Priority = VeryLow
		return
	}

	t.Priority = p
}
