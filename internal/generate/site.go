package generate

import (
	"fmt"
	"strings"
)

// SiteParts are what the html target shows that other generators make,
// and the problems it lists; specarch gathers them before the page is
// written.
type SiteParts struct {
	// Workflows are each workflow's diagram as specarch-gen-bpmn draws it
	// in SVG, by the workflow's name.
	Workflows map[string]string
	// Previews are each page's screen as specarch-gen-ui writes it, with
	// its style sheet inside and its scripts left out, by the page's name.
	Previews map[string]string
	// NoPreview says, by page name, why a page has no screen preview, and
	// NoPreviews why no page has one, when that is so.
	NoPreview  map[string]string
	NoPreviews string
	// Problems are every error, warning and open question in the order of
	// the problems file.
	Problems []Listed
}

// Listed is one problem as the problems file lists it, and the pointer of
// the entry it marks ("" for one outside the specification).
type Listed struct {
	ID, Severity, Rule, Message string
	// Line is the problem's line in the problems file, and Notes its
	// notes there.
	Line    string
	Notes   []string
	Pointer string
	// UnnamedMessage and UnnamedLine are an open question's Message and
	// Line with InternalStakeholder in the place of the role that decides
	// it, for a document for everyone.
	UnnamedMessage, UnnamedLine string
}

// anchor is a pointer as an id and a fragment: the pointer's URI fragment
// form of RFC 6901, section 6, every byte RFC 3986 does not allow in a
// fragment percent-encoded, so the id is the fragment a link carries.
func anchor(ptr string) string {
	var b strings.Builder
	for i := 0; i < len(ptr); i++ {
		c := ptr[i]
		if 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9' || strings.IndexByte("-._~!$&'()*+,;=:@/?", c) >= 0 {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}
