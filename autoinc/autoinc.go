package autoinc

const InboxID uint64 = 0

type autoIncrement struct {
	project, section, task, label uint64
}

var autoInc = autoIncrement{
	project: InboxID + 1,
}

func Project() (id uint64) {
	id = autoInc.project
	autoInc.project++
	return
}

func Section() (id uint64) {
	id = autoInc.section
	autoInc.section++
	return
}

func Task() (id uint64) {
	id = autoInc.task
	autoInc.task++
	return
}

func Label() (id uint64) {
	id = autoInc.label
	autoInc.label++
	return
}

func IsValidProject(id uint64) bool {
	return id < autoInc.project
}

func IsValidSection(id uint64) bool {
	return id < autoInc.section
}

func IsValidTask(id uint64) bool {
	return id < autoInc.task
}

func IsValidLabel(id uint64) bool {
	return id < autoInc.label
}

func SectionSave() {
	// TODO how to handle if saving to DB doesn't work?
}
