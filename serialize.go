package todolist

type serialize interface {
	MarshalJ() []byte
	UnmarshalJ([]byte) error
	setID(id uint64)
}

func (p *Project) setID(id uint64) {
	p.ID = id
}
