package todolist

import (
	"github.com/speedyhoon/todolist/autoinc"
	"strings"
	"time"
)

type Label struct {
	ID       uint64
	Name     string
	Created  time.Time
	Modified time.Time
}

var labels []Label

func AddLabel(projectID *uint64, name string) {
	name = strings.TrimSpace(name)
	if name == "" {
		return
	}

	label := Label{
		ID:      autoinc.Label(),
		Name:    name,
		Created: time.Now(),
	}

	if projectID == nil {
		labels = append(labels, label)
		return
	}

	p, _ := ProjectById(*projectID)
	p.Labels = append(p.Labels, label)
}

func hasLabel(projectId *uint64, name string) bool {
	if projectId != nil {
		project, _ := ProjectById(*projectId)
		if project.HasLabel(name) {
			return true
		}
	}

	for i := range labels {
		if labels[i].Name == name {
			return true
		}
	}

	return false
}

func (p *Project) HasLabel(name string) bool {
	if p == nil {
		return false
	}

	for i := range p.Labels {
		if p.Labels[i].Name == name {
			return true
		}
	}

	return false
}
