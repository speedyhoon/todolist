package todolist

import (
	"github.com/speedyhoon/frm"
	"github.com/speedyhoon/vl"
)

const (
	frmProjectInsert = 5
)

func init() {
	post(urlAddProject, frmProjectInsert, projectInsert)

	frm.GetFields = func(id uint8) []frm.Field {
		switch id {
		case frmProjectInsert:
			return []frm.Field{
				{Name: "n", Vl: vl.StrReq},
				{Name: "c", Vl: vl.StrReq},
			}
		}
		return nil
	}
}
