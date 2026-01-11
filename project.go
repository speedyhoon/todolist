package todolist

import (
	"github.com/speedyhoon/clr"
	"github.com/speedyhoon/frm"
	"github.com/speedyhoon/todolist/autoinc"
	"strconv"
	"strings"
	"time"
)

type Project struct {
	ID            uint64
	Name          string
	Description   string
	Created       time.Time
	Parent        uint64
	Color         clr.C16
	Icon          []byte
	Hidden        bool
	Trashed       bool
	Labels        []Label // Unique labels in each project.
	SortOrder     uint64  // Order that projects are displayed in.
	Tasks         []Task
	Sections      []Section
	UnfinishedQty uint16
}

func AddProject(name string, color clr.C16) (_ *Project, id uint64) {
	id = autoinc.Project()
	dataProjects = append(dataProjects, Project{
		ID:      id,
		Name:    name,
		Created: time.Now(),
		Color:   color, // clr.RandomC16(), // color.Hex3(rando.Uint16n(color.Max3)),
	})
	return nil, id
}

func (p *Project) Delete() {
	p.Trashed = true
}

func (p *Project) Hide() {
	p.Hidden = true
}

func (p *Project) SetColor(c clr.C16) {
	p.Color = c
}

func (p *Project) SetOrder(o uint64) {
	p.SortOrder = o
}

//func (w http.ResponseWriter, r *http.Request) {
//http.Redirect(w, r, r.Referer(), http.StatusMethodNotAllowed)
//}

// FromHex6 converts a 4-digit hexadecimal string into a 16-bit color.
//
//	FromHex6("#F60F")
func FromHex6(color string) (clr.C16, error) {
	color = strings.TrimPrefix(color, "#")
	u64, err := strconv.ParseUint(color, 16, 24)
	if err != nil {
		return 0, clr.ErrInvalid
	}

	return clr.C16(u64), nil
}

func projectInsert(f frm.Form) (string, error) {
	c, err := FromHex6(f.Fields[1].Str())
	if err != nil {
		inf.Println(err, f.Fields[0].Str(), f.Fields[1].Str())
		return urlHome, err
	}
	_, id := AddProject(f.Fields[0].Str(), c)
	//http.Redirect(w, r, urlHome, http.StatusSeeOther)

	// Try to find an existing club and insert and insert one if it doesn't exist.
	//clubID, err := clubInsertIfNone(f.Fields[0].Str())
	//if err != nil {
	//	return "", err
	//}

	// Insert the new event into the database.
	//ID, err := (&Event{
	//	ClubID:   clubID,
	//	Name:     f.Fields[1].Str(),
	//	DateTime: f.Fields[2].Time(),
	//	Closed:   false,
	//	AutoInc:  AutoInc{Range: 1}, // The next incremental range id to use.
	//}).insert()
	return urlProject + strconv.FormatUint(uint64(id), 10), nil
}

func ProjectById(id uint64) (*Project, error) {
	if autoinc.IsValidProject(id) {
		// Project with that ID does not exist.
		return nil, ErrProjectID
	}

	for _, p := range dataProjects {
		if p.ID == id {
			return &p, nil
		}
	}

	return nil, ErrProjectID
}

func (p *Project) sectionInsert(s Section) (uint64, error) {
	s.Id = autoinc.Section()
	p.Sections = append(p.Sections, s)
	return s.Id, nil
}

func ProjectGet(id ID) (*Project, error) {
	var p Project
	return &p, getter2(tblProject(), id, &p)
}
