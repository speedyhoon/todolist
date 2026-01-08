package todolist

func (p *Project) MarshalJ() []byte {
	return []byte(p.Name)
}

func (p *Project) UnmarshalJ(b []byte) error {
	p.Name = string(b)

	//if len(b) < 2 {
	//	return jay.ErrUnexpectedEOB
	//}
	//at, ok := jay.ReadStrings8nbXt(b[2:], &t.One, b[0], 2)
	//if !ok {
	//	return jay.ErrUnexpectedEOB
	//}
	//if !jay.ReadStrings8Ok(b[at:], &t.Two, b[1]) {
	//	return jay.ErrUnexpectedEOB
	//}
	return nil
}
