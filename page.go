package todolist

type page struct {
	Title, Menu, MenuID, Heading string
	Data                         any
	Error                        error
	template                     string
	SubTemplate                  string // Which template to load within the main template.
	StatusCode                   int    // HTTP status code (200, 404, etc.)
	//skipCSP                      bool
	//Theme                        *ID
	//Menu                         []menu
}
