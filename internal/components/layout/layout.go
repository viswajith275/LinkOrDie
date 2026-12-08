package layout

import "github.com/a-h/templ"

// Props are the pieces a page hands to a layout.
// Content is itself a component, which is how layouts compose pages.
type AppProps struct {
	Title    string
	UserName string
	Active   string
	Content  templ.Component
}

type AuthProps struct {
	Title   string
	Content templ.Component
}

type BareProps struct {
	Title   string
	Content templ.Component
}
