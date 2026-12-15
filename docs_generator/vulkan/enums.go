package vulkan

import (
	"encoding/xml"
	"fmt"
	"io"
	"regexp"
	"strings"
)

// vk.xml supplies relationships which aren't present in the C declarations,
// especially aliases of 64-bit flags and the structure for each sType.
type enumRegistry struct {
	types        map[string]bool
	aliases      map[string]string
	descriptions map[string]string
}

func readRegistry(r io.Reader) (*enumRegistry, error) {
	type entry struct {
		Name    string `xml:"name,attr"`
		Alias   string `xml:"alias,attr"`
		Comment string `xml:"comment,attr"`
	}
	var registry struct {
		XMLName xml.Name `xml:"registry"`
		Groups  []struct {
			Name   string  `xml:"name,attr"`
			Kind   string  `xml:"type,attr"`
			Values []entry `xml:"enum"`
		} `xml:"enums"`
		Core       []entry `xml:"feature>require>enum"`
		Extensions []entry `xml:"extensions>extension>require>enum"`
		Types      []struct {
			Name    string `xml:"name,attr"`
			Members []struct {
				Value string `xml:"values,attr"`
			} `xml:"member"`
		} `xml:"types>type"`
	}
	if err := xml.NewDecoder(r).Decode(&registry); err != nil {
		return nil, err
	}
	index := &enumRegistry{types: make(map[string]bool), aliases: make(map[string]string), descriptions: make(map[string]string)}
	add := func(entries []entry) {
		for _, e := range entries {
			if e.Alias != "" {
				index.aliases[e.Name] = e.Alias
			}
			if e.Comment != "" && !strings.Contains(e.Comment, "<<") {
				index.descriptions[e.Name] = e.Comment
			}
		}
	}
	for _, group := range registry.Groups {
		if group.Kind == "enum" || group.Kind == "bitmask" {
			index.types[group.Name] = true
			add(group.Values)
		}
	}
	add(registry.Core)
	add(registry.Extensions)
	for _, t := range registry.Types {
		for _, m := range t.Members {
			if strings.HasPrefix(m.Value, "VK_STRUCTURE_TYPE_") {
				index.descriptions[m.Value] = fmt.Sprintf("Use as `sType` for [%s](%s%s.html).", t.Name, pagesURL, t.Name)
			}
		}
	}
	return index, nil
}

type enumValue struct {
	parent, value, provider string
}

var (
	assignment = regexp.MustCompile(`^(VK_\w+) = ([^,;]+)[,;]$`)
	// The Markdown converter escapes underscores in links but not inline code.
	valueLink   = regexp.MustCompile(`^[-|] (?:\[(VK[\w\\]+)\]\([^)]+\)|\x60(VK_\w+)\x60|(VK[\w\\]+))[:,]? (.+)$`)
	coreVersion = regexp.MustCompile(`^VK_VERSION_(\d+)_(\d+)$`)
)

// Only index declarations actually emitted by makeSpec. vk.xml also contains
// reserved bits and Vulkan SC values which aren't part of this build.
func (reg *enumRegistry) hovers(pages map[string]string) (map[string]string, error) {
	values := make(map[string]enumValue)
	for parent := range reg.types {
		lines := strings.Split(pages[parent], "\n")
		var provider string
		var inEnum bool
		for _, raw := range lines {
			line := strings.TrimSpace(raw)
			if after, ok := strings.CutPrefix(line, "// Provided by "); ok {
				provider = after
			} else if line == "typedef enum "+parent+" {" {
				inEnum = true
			} else if line == "} "+parent+";" {
				inEnum = false
			} else if decl, flag := strings.CutPrefix(line, "static const "+parent+" "); inEnum || flag {
				if match := assignment.FindStringSubmatch(decl); match != nil {
					values[match[1]] = enumValue{parent, match[2], provider}
				}
			}
		}
		// Descriptions can precede the declaration, e.g. VkPerformanceValueTypeINTEL.
		for i, raw := range lines {
			if match := valueLink.FindStringSubmatch(raw); match != nil {
				name := strings.ReplaceAll(match[1]+match[2]+match[3], "\\_", "_")
				if values[name].parent == parent {
					if text := description(lines, i, match[4]); text != "" {
						reg.descriptions[name] = text
					}
				}
			}
		}
	}
	hovers := make(map[string]string, len(values))
	for name, entry := range values {
		target := name
		for hops := 0; reg.aliases[target] != ""; hops++ {
			target = reg.aliases[target]
			if hops >= len(reg.aliases) || values[target].parent != entry.parent {
				return nil, fmt.Errorf("invalid alias for %s: %s", name, target)
			}
		}
		number := values[target].value
		if strings.HasPrefix(number, "VK_") || entry.provider == "" {
			return nil, fmt.Errorf("incomplete declaration for %s", name)
		}
		md := fmt.Sprintf("```c\n%s = %s\n```\n\n[%s](%s%s.html) · %s", name, number, entry.parent, pagesURL, entry.parent, formatProvider(entry.provider, pages))
		if target != name {
			md += "\n\nAlias of `" + target + "`."
		}
		if text := reg.descriptions[target]; text != "" {
			md += "\n\n" + text
		}
		hovers[name] = md
	}
	return hovers, nil
}

func formatProvider(provider string, pages map[string]string) string {
	if v := coreVersion.FindStringSubmatch(provider); v != nil {
		return "Vulkan " + v[1] + "." + v[2]
	}
	if _, ok := pages[provider]; ok {
		return fmt.Sprintf("[%s](%s%s.html)", provider, pagesURL, provider)
	}
	return "`" + provider + "`"
}

func description(lines []string, i int, text string) string {
	// Some reference pages describe values in a table. Retain the column
	// labels and only the row for this value.
	if strings.HasPrefix(lines[i], "| ") {
		j := i
		for j > 0 && strings.HasPrefix(lines[j-1], "|") {
			j--
		}
		if j+1 < i && strings.HasPrefix(lines[j+1], "|---") {
			return strings.Join([]string{lines[j], lines[j+1], lines[i]}, "\n")
		}
		return ""
	}
	// Keep nested lists, e.g. the stages included in ALL_GRAPHICS.
	end := i + 1
	for end < len(lines) && (lines[end] == "" || strings.HasPrefix(lines[end], "  ")) {
		end++
	}
	text = strings.TrimPrefix(text, "- ")
	text = strings.TrimPrefix(text, "bit ")
	if before, ok := strings.CutSuffix(text, " as computed by this example:"); ok {
		text = before + "."
	}
	if len(text) > 0 && text[0] >= 'a' && text[0] <= 'z' {
		text = strings.ToUpper(text[:1]) + text[1:]
	}
	return strings.TrimSpace(text + "\n" + strings.Join(lines[i+1:end], "\n"))
}
