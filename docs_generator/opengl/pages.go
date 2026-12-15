package opengl

import (
	"archive/tar"
	"bytes"
	"fmt"
	"io"
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

const referenceURL = "https://registry.khronos.org/OpenGL-Refpages/gl4/html/"
const legacyURL = "https://registry.khronos.org/OpenGL-Refpages/gl2.1/xhtml/"

func specURL(version, profile string) string {
	return "https://registry.khronos.org/OpenGL/specs/gl/glspec" + strings.ReplaceAll(version, ".", "") + "." + profile + ".pdf"
}

type parameter struct {
	function string
	names    []string
	text     string
}

type page struct {
	url                                string
	name, summary, description, notice string
	prototypes                         map[string][]string
	params                             []parameter
	errors                             []string
}

type definition struct{ source, text string }

type references struct {
	version     string
	pages       map[string]*page
	functions   map[string]*page
	definitions map[string]definition
	mentions    map[string]map[string]bool
	freeB       string
}

var refFile = regexp.MustCompile(`^gl4/html/(gl[A-Z][a-zA-Z0-9]*)\.xhtml$`)
var legacyFile = regexp.MustCompile(`^gl2\.1/xhtml/(gl[A-Z][a-zA-Z0-9]*)\.xml$`)

func readReferences(data []byte, api desktop) (*references, error) {
	refs := &references{
		version: api.version,
		pages:   map[string]*page{}, functions: map[string]*page{},
		definitions: map[string]definition{}, mentions: map[string]map[string]bool{},
	}
	tr := tar.NewReader(bytes.NewReader(data))
	for {
		header, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		m := refFile.FindStringSubmatch(header.Name)
		legacy := false
		if m == nil {
			m = legacyFile.FindStringSubmatch(header.Name)
			legacy = m != nil
		}
		if m == nil && header.Name != "LICENSES/LicenseRef-FreeB.txt" {
			continue
		}
		content, err := io.ReadAll(tr)
		if err != nil {
			return nil, err
		}
		clean := strings.ReplaceAll(string(content), "\r", "")
		if m == nil {
			refs.freeB = clean
			continue
		}
		if err := refs.add(m[1], clean, legacy, api.legacy); err != nil {
			return nil, err
		}
	}
	if refs.freeB == "" {
		return nil, fmt.Errorf("missing OpenGL-Refpages FreeB license")
	}
	return refs, nil
}

func plain(s *goquery.Selection) string {
	return strings.Join(strings.Fields(s.Text()), " ")
}

func inline(s *goquery.Selection) string {
	if s.Length() == 0 || s.Find("math, .equation").Length() != 0 {
		return ""
	}
	s = s.Clone()
	s.Find("table, .informaltable, dl, .variablelist").Remove()
	s.Find("code, .function").Each(func(_ int, c *goquery.Selection) {
		if t := plain(c); t != "" {
			c.SetText("`" + t + "`")
		}
	})
	text := plain(s)
	if strings.HasSuffix(text, ":") || len(text) > 650 {
		return ""
	}
	return text
}

func (refs *references) add(name, html string, legacy bool, legacyFunctions map[string]string) error {
	// XHTML has self-closing script elements that swallow the rest of the
	// document when parsed as HTML. Only the body contains reference material.
	_, body, ok := strings.Cut(html, "<body>")
	if !ok {
		return fmt.Errorf("%s: missing XHTML body", name)
	}
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(body))
	if err != nil {
		return err
	}
	url := link(name)
	functions := doc.Find(".refsynopsisdiv .fsfunc").FilterFunction(func(_ int, s *goquery.Selection) bool {
		return (legacyFunctions[plain(s)] != "") == legacy
	})
	if legacy {
		// 2.1 uses anchors inside sections. Skip redirects and pages whose
		// functions already have modern documentation.
		if functions.Length() == 0 {
			return nil
		}
		url = legacyURL + name + ".xml"
		doc.Find(".refsect1 > a[id]").Each(func(_ int, s *goquery.Selection) {
			s.Parent().SetAttr("id", s.AttrOr("id", ""))
		})
	}
	_, summary, _ := strings.Cut(plain(doc.Find(".refnamediv p").First()), "—")
	p := &page{url: url, name: name, summary: strings.TrimSpace(summary), notice: plain(doc.Find("#Copyright p, #copyright p"))}
	if p.summary == "" || p.notice == "" {
		return fmt.Errorf("%s: missing summary or copyright", name)
	}
	refs.pages[url] = p
	p.prototypes = map[string][]string{}
	functions.Each(func(_ int, s *goquery.Selection) {
		fn := plain(s)
		refs.functions[fn] = p
		p.prototypes[fn] = s.Closest("table").Find(".pdparam").Map(func(_ int, arg *goquery.Selection) string { return plain(arg) })
	})
	p.description = inline(doc.Find("#description > p").First())
	doc.Find("#errors > p").Each(func(_ int, s *goquery.Selection) {
		if t := inline(s); t != "" {
			p.errors = append(p.errors, t)
		}
	})
	doc.Find("#parameters dt, #parameters2 dt").Each(func(_ int, dt *goquery.Selection) {
		var names []string
		dt.Find(".parameter code").Each(func(_ int, s *goquery.Selection) {
			names = append(names, strings.FieldsFunc(plain(s), func(r rune) bool { return r == ',' || r == ' ' })...)
		})
		if len(names) == 0 {
			return
		}
		section := dt.Closest(".refsect1")
		fn := plain(section.Find("h2 .function").First())
		t := inline(dt.Next().ChildrenFiltered("p").First())
		if t == "" {
			values := dt.Next().Find("tr td:first-child code.constant").Map(func(_ int, c *goquery.Selection) string { return "`" + plain(c) + "`" })
			if len(values) > 0 {
				t = strings.Join(values[:min(len(values), 4)], ", ") + " · "
			}
			t += "[See full parameter details](" + url + "#" + section.AttrOr("id", "parameters") + ")"
		}
		p.params = append(p.params, parameter{fn, names, t})
	})
	// Keep core constants independent of legacy semantics.
	if legacy {
		return nil
	}
	// Only treat explicit definition lists and two-column target tables as
	// definitions. An occurrence in an error condition can mean the opposite.
	doc.Find("dt").Each(func(_ int, dt *goquery.Selection) {
		token := plain(dt)
		if !strings.HasPrefix(token, "GL_") {
			return
		}
		if t := inline(dt.Next().ChildrenFiltered("p").First()); t != "" {
			refs.definitions[token] = definition{name, t}
		}
	})
	doc.Find("#parameters tr").Each(func(_ int, row *goquery.Selection) {
		cells := row.ChildrenFiltered("td")
		if cells.Length() != 2 {
			return
		}
		token := plain(cells.First())
		if strings.HasPrefix(token, "GL_") && refs.definitions[token].text == "" {
			refs.definitions[token] = definition{name, inline(cells.Last())}
		}
	})
	doc.Find("#parameters code.constant, #description code.constant").Each(func(_ int, s *goquery.Selection) {
		token := plain(s)
		if refs.mentions[token] == nil {
			refs.mentions[token] = map[string]bool{}
		}
		refs.mentions[token][name] = true
	})
	return nil
}

var doubleUniform = regexp.MustCompile(`^gl(Program)?Uniform(Matrix)?[1-4](x[2-4])?dv?$`)
var packedAttrib = regexp.MustCompile(`^glVertexAttribP[1-4]uiv$`)

// Some family pages omit variants in the synopsis. Never guess a family
// from an arbitrary prefix, e.g. glClear and glClearBuffer are distinct.
func (refs *references) lookup(name string) *page {
	if p := refs.functions[name]; p != nil {
		return p
	}
	switch {
	case doubleUniform.MatchString(name):
		return refs.functions[strings.Replace(name, "d", "f", 1)]
	case packedAttrib.MatchString(name):
		return refs.pages[link("glVertexAttrib")]
	case name == "glSpecializeShader":
		return &page{url: specURL(refs.version, "core"), summary: "Specialize a SPIR-V shader for an entry point."}
	}
	return nil
}
