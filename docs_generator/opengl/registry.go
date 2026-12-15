package opengl

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

type declaration struct {
	Name  string `xml:"name"`
	Raw   string `xml:",innerxml"`
	Group string `xml:"group,attr"`
}

type command struct {
	Proto  declaration   `xml:"proto"`
	Params []declaration `xml:"param"`
}

type token struct {
	Name  string `xml:"name,attr"`
	Value string `xml:"value,attr"`
	Group string `xml:"group,attr"`
}

type block struct {
	Profile  string  `xml:"profile,attr"`
	Commands []token `xml:"command"`
	Enums    []token `xml:"enum"`
}

type registry struct {
	Comment  string    `xml:"comment"`
	Commands []command `xml:"commands>command"`
	Enums    []token   `xml:"enums>enum"`
	Features []feature `xml:"feature"`
}

type feature struct {
	API     string  `xml:"api,attr"`
	Number  string  `xml:"number,attr"`
	Require []block `xml:"require"`
	Remove  []block `xml:"remove"`

	major, minor int
}

type desktop struct {
	version      string
	core, legacy map[string]string
}

// Compatibility coverage is limited to commands. Core also includes enums.
func (b block) apply(d desktop, version string) {
	update := func(symbols map[string]string, tokens []token) {
		for _, t := range tokens {
			if version == "" {
				delete(symbols, t.Name)
			} else if symbols[t.Name] == "" {
				symbols[t.Name] = version
			}
		}
	}
	if b.Profile == "" || b.Profile == "core" {
		update(d.core, b.Commands)
		update(d.core, b.Enums)
	}
	if b.Profile == "" || b.Profile == "compatibility" {
		update(d.legacy, b.Commands)
	}
}

// Only desktop features participate. A symbol can be removed from core
// and later restored, so classify compatibility functions after the last feature.
func (r registry) desktop() (desktop, error) {
	var features []feature
	for _, f := range r.Features {
		if f.API != "gl" {
			continue
		}
		if _, err := fmt.Sscanf(f.Number, "%d.%d", &f.major, &f.minor); err != nil || f.major < 1 || f.minor < 0 || fmt.Sprintf("%d.%d", f.major, f.minor) != f.Number {
			return desktop{}, fmt.Errorf("invalid desktop OpenGL version %q", f.Number)
		}
		features = append(features, f)
	}
	if len(features) == 0 {
		return desktop{}, fmt.Errorf("no desktop OpenGL features in gl.xml")
	}
	slices.SortStableFunc(features, func(a, b feature) int {
		return cmp.Or(cmp.Compare(a.major, b.major), cmp.Compare(a.minor, b.minor))
	})
	d := desktop{version: features[len(features)-1].Number, core: map[string]string{}, legacy: map[string]string{}}
	for _, f := range features {
		for _, b := range f.Require {
			b.apply(d, f.Number)
		}
		for _, b := range f.Remove {
			b.apply(d, "")
		}
	}
	for name := range d.core {
		delete(d.legacy, name)
	}
	return d, nil
}

var xmlTags = regexp.MustCompile(`<[^>]+>`)

func (d declaration) text() string {
	return strings.Join(strings.Fields(xmlTags.ReplaceAllString(d.Raw, "")), " ")
}

func (c command) signature() string {
	var args []string
	for _, p := range c.Params {
		args = append(args, p.text())
	}
	if len(args) == 0 {
		args = append(args, "void")
	}
	prefix := c.Proto.text() + "("
	sig := prefix + strings.Join(args, ", ") + ");"
	if len(sig) > 76 {
		sig = prefix + "\n    " + strings.Join(args, ",\n    ") + ");"
	}
	return sig
}
