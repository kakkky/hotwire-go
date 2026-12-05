package attrs

import (
	"bytes"
	"context"
	"html/template"
	"io"

	"github.com/a-h/templ"
	templruntime "github.com/a-h/templ/runtime"
)

// Attrs is a collection of HTML attributes (key/value pairs) in an
// engine-neutral form. It is defined as a slice of templ.KeyValue so
// a-h/templ can use it directly, and it also exposes an html/template
// rendering via HTMLAttr. See the package doc for how the two paths are
// wired up.
type Attrs []templ.KeyValue[string, any]

// Items satisfies the templ.Attributes interface by returning the
// receiver as a slice. It is what allows Attrs to be used with the
// a-h/templ spread-attributes syntax `<... { attrHelper()... }>`.
func (a Attrs) Items() []templ.KeyValue[string, any] {
	return []templ.KeyValue[string, any](a)
}

// HTMLAttr renders the attributes for html/template. It delegates to
// templruntime.RenderAttributes so the escaping and formatting rules match the
// a-h/templ path (boolean-valued attributes render as a bare name, string
// values are attribute-quoted and escaped) and returns the result as
// template.HTMLAttr so it is spliced into a tag without further escaping.
func (a Attrs) HTMLAttr() template.HTMLAttr {
	var buf bytes.Buffer
	// html/template has no place before the tag for the functions of
	// templ.ComponentScript values, so they are dropped. The element name is
	// not known here either.
	_ = templruntime.RenderAttributes(context.Background(), &buf, io.Discard, "", a)
	return template.HTMLAttr(buf.String())
}
