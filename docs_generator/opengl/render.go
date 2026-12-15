package opengl

import (
	"cmp"
	"encoding/xml"
	"fmt"
	"maps"
	"slices"
	"strings"
)

func link(name string) string {
	return referenceURL + name + ".xhtml"
}

func functionMarkdown(c command, version string, p *page) string {
	// Refpages sometimes use different argument names than the registry.
	// Match by position only for an exact prototype with the same arity.
	prototype := p.prototypes[c.Proto.Name]
	aliases := map[string]string{}
	var substitutions []string
	if len(prototype) == len(c.Params) {
		for i, arg := range c.Params {
			alt := prototype[i]
			if alt != "" && alt != arg.Name && slices.ContainsFunc(p.params, func(param parameter) bool { return slices.Contains(param.names, alt) }) {
				aliases[arg.Name] = alt
				substitutions = append(substitutions, "`"+alt+"`", "`"+arg.Name+"`")
			}
		}
	}
	rename := strings.NewReplacer(substitutions...)
	var out strings.Builder
	fmt.Fprintf(&out, "[**%s**](%s) · OpenGL %s", c.Proto.Name, p.url, version)
	if p.summary != "" {
		fmt.Fprintf(&out, "\n\n%s", p.summary)
	}
	fmt.Fprintf(&out, "\n\n```c\n%s\n```", c.signature())
	if p.description != "" {
		fmt.Fprintf(&out, "\n\n%s", rename.Replace(p.description))
	}
	var params []string
	for _, param := range p.params {
		if param.function != "" && param.function != c.Proto.Name {
			continue
		}
		var names []string
		for _, arg := range c.Params {
			key := cmp.Or(aliases[arg.Name], arg.Name)
			if slices.Contains(param.names, key) {
				names = append(names, "`"+arg.Name+"`")
			}
		}
		if len(names) > 0 {
			params = append(params, "- "+strings.Join(names, ", ")+" — "+rename.Replace(param.text))
		}
	}
	if len(params) > 0 {
		fmt.Fprintf(&out, "\n\n**Parameters**\n\n%s", strings.Join(params, "\n"))
	}
	if len(p.errors) > 0 {
		heading := "Errors"
		if p.name != c.Proto.Name || len(p.prototypes) > 1 {
			heading += " for the " + p.name + " family"
		}
		fmt.Fprintf(&out, "\n\n**%s**\n", heading)
		for _, t := range p.errors[:min(len(p.errors), 4)] {
			fmt.Fprintf(&out, "\n- %s", rename.Replace(t))
		}
		if len(p.errors) > 4 {
			fmt.Fprintf(&out, "\n- [All errors](%s#errors)", p.url)
		}
	}
	return out.String()
}

func (refs *references) constantMarkdown(t token, version string, groups map[string]map[string]bool) string {
	def := refs.definitions[t.Name]
	related := refs.mentions[t.Name]
	if len(related) == 0 {
		related = map[string]bool{}
		for _, group := range strings.Split(t.Group, ",") {
			maps.Copy(related, groups[group])
		}
	}
	names := slices.SortedFunc(maps.Keys(related), func(a, b string) int {
		if len(a) != len(b) {
			return cmp.Compare(len(a), len(b))
		}
		return strings.Compare(a, b)
	})
	source := def.source
	if source == "" && len(names) > 0 {
		source = names[0]
	}
	url := link(source)
	if source == "" {
		url = specURL(refs.version, "core")
	}
	result := fmt.Sprintf("[**%s**](%s) · OpenGL %s\n\n```c\n%s = %s\n```", t.Name, url, version, t.Name, t.Value)
	if def.text != "" {
		result += "\n\n**" + def.source + "** — " + def.text
	}
	var links []string
	for _, name := range names[:min(4, len(names))] {
		links = append(links, "["+name+"]("+link(name)+")")
	}
	if len(links) > 0 {
		result += "\n\n**Related pages** · " + strings.Join(links, " · ")
	}
	return result
}

type Bundle struct {
	Version              string
	LegacyCount          int
	Functions, Constants map[string]string
	Notice               string
}

// Build joins desktop declarations with the current and fixed-function pages.
func Build(registryXML, archive []byte) (*Bundle, error) {
	var r registry
	if err := xml.Unmarshal(registryXML, &r); err != nil {
		return nil, err
	}
	api, err := r.desktop()
	if err != nil {
		return nil, err
	}
	refs, err := readReferences(archive, api)
	if err != nil {
		return nil, err
	}
	out := &Bundle{Version: api.version, Functions: map[string]string{}, Constants: map[string]string{}}
	groups := map[string]map[string]bool{}
	withParams, withErrors, withLegacyPages := 0, 0, 0
	for _, c := range r.Commands {
		name := c.Proto.Name
		if version := api.legacy[name]; version != "" {
			p := refs.functions[name]
			if p == nil {
				p = &page{url: specURL(api.version, "compatibility")}
			} else {
				withLegacyPages++
			}
			out.Functions[name] = functionMarkdown(c, version+" · **Legacy (compatibility profile)**", p)
			out.LegacyCount++
			continue
		}
		if api.core[name] == "" {
			continue
		}
		p := refs.lookup(name)
		if p == nil {
			// A new registry release can precede its reference pages.
			p = &page{url: specURL(api.version, "core")}
		}
		out.Functions[name] = functionMarkdown(c, api.core[name], p)
		if len(p.params) > 0 {
			withParams++
		}
		if len(p.errors) > 0 {
			withErrors++
		}
		for _, arg := range c.Params {
			if arg.Group == "" || p.name == "" {
				continue
			}
			if groups[arg.Group] == nil {
				groups[arg.Group] = map[string]bool{}
			}
			groups[arg.Group][p.name] = true
		}
	}
	for _, t := range r.Enums {
		if api.core[t.Name] != "" && t.Value != "" {
			out.Constants[t.Name] = refs.constantMarkdown(t, api.core[t.Name], groups)
		}
	}
	coreCount := len(out.Functions) - out.LegacyCount
	if coreCount+len(out.Constants) != len(api.core) || out.LegacyCount != len(api.legacy) || len(out.Constants) < 1300 {
		return nil, fmt.Errorf("incomplete OpenGL registry (%d core functions, %d legacy functions, %d constants)", coreCount, out.LegacyCount, len(out.Constants))
	}
	if withLegacyPages < 340 {
		return nil, fmt.Errorf("incomplete legacy OpenGL reference content (%d commands)", withLegacyPages)
	}
	// Refuse a silent loss of reference content if the XHTML layout changes.
	if withParams < 600 || withErrors < 550 || len(refs.mentions) < 1000 {
		return nil, fmt.Errorf("incomplete OpenGL reference content (%d commands with parameters, %d with errors, %d referenced constants)", withParams, withErrors, len(refs.mentions))
	}
	if !strings.Contains(r.Comment, "SPDX-License-Identifier: Apache-2.0") {
		return nil, fmt.Errorf("check gl.xml license")
	}
	var notice strings.Builder
	fmt.Fprintf(&notice, "OpenGL-Registry/xml/gl.xml\nhttps://github.com/KhronosGroup/OpenGL-Registry\n%s\nSee Apache-2.0.txt.\n\n", strings.TrimSpace(strings.SplitN(r.Comment, "SPDX", 2)[0]))
	notice.WriteString("OpenGL desktop reference pages\nhttps://github.com/KhronosGroup/OpenGL-Refpages\nOpen Publication License v1.0: https://opencontent.org/openpub/\n\n")
	byNotice := map[string][]string{}
	for _, url := range slices.Sorted(maps.Keys(refs.pages)) {
		credit := refs.pages[url].notice
		byNotice[credit] = append(byNotice[credit], url)
	}
	for _, credit := range slices.Sorted(maps.Keys(byNotice)) {
		fmt.Fprintf(&notice, "%s\n%s\n\n", credit, strings.Join(byNotice[credit], "\n"))
	}
	out.Notice = notice.String() + refs.freeB
	return out, nil
}
