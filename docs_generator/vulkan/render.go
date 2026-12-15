package vulkan

import (
	"bytes"
	"fmt"
	"html"
	"io"
	"regexp"
	"strconv"
	"strings"

	"github.com/JohannesKaufmann/html-to-markdown/v2/converter"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/base"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/commonmark"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/table"
	"github.com/PuerkitoBio/goquery"
)

const pagesURL = "https://docs.vulkan.org/refpages/latest/refpages/source/"
const specURL = "https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html"

var identifier = regexp.MustCompile(`^[A-Za-z_][A-Za-z_0-9]*$`)
var tablePadding = regexp.MustCompile(` {2,}\|`)
var tableDivider = regexp.MustCompile(`-{4,}\|`)
var formula = regexp.MustCompile(`(?s)\\\((.*?)\\\)|\\\[(.*?)\\\]`)

func render(name string, data io.Reader) (string, error) {
	raw, err := io.ReadAll(data)
	if err != nil {
		return "", err
	}
	// With TRANSLATEMATH disabled we can preserve the original TeX.
	// Flattening KaTeX layout spans would reverse fractions in Markdown.
	raw = formula.ReplaceAll(raw, []byte(`<code>$1$2</code>`))
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(raw))
	if err != nil {
		return "", err
	}
	article := doc.Find("#content")
	intro := doc.Find("#header")
	title := intro.Find("h1").Text()
	summary := strings.Join(strings.Fields(intro.Find("p").First().Text()), " ")
	if title != name+"(3) Manual Page" || summary == "" || article.Find("#_document_notes").Length() != 1 {
		return "", fmt.Errorf("incomplete or unexpected reference article")
	}
	summary = strings.TrimPrefix(summary, name+" - ")
	url := pagesURL + name + ".html"
	article.Find("#_c_specification").Remove()
	prepareSections(article)
	prepareSidebars(article)
	article.Find("table.tableblock td br").ReplaceWithHtml(" ")
	prepareCode(article)
	// Fragment-only cross-references in standalone man pages can point
	// to anchors in the full specification.
	article.Find(`a[href^="#"]`).Each(func(_ int, link *goquery.Selection) {
		href, _ := link.Attr("href")
		if href == "#" {
			link.SetAttr("href", url)
		} else if doc.Find("[id="+strconv.Quote(href[1:])+"]").Length() == 0 {
			link.SetAttr("href", specURL+href)
		}
	})

	conv := converter.NewConverter(converter.WithPlugins(
		base.NewBasePlugin(), commonmark.NewCommonmarkPlugin(), table.NewTablePlugin(),
	))
	body, err := conv.ConvertNode(article.Get(0), converter.WithDomain(url))
	if err != nil {
		return "", err
	}
	if len(bytes.TrimSpace(body)) == 0 {
		return "", fmt.Errorf("empty Markdown")
	}
	header := fmt.Sprintf("[**%s**](%s) — %s\n\n", name, url, summary)
	lines := strings.Split(strings.TrimSpace(string(body)), "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " \t")
		// Avoid padding every cell to the width of the longest URL.
		if strings.HasPrefix(line, "|") {
			lines[i] = tablePadding.ReplaceAllString(lines[i], " |")
			lines[i] = tableDivider.ReplaceAllString(lines[i], "---|")
		}
		if lines[i] != "" && strings.HasSuffix(line, "  ") {
			lines[i] += "\\"
		}
	}
	return header + strings.Join(lines, "\n") + "\n", nil
}

func prepareSections(article *goquery.Selection) {
	article.Find("#_document_notes, #_copyright, #_other_extension_metadata, #_issues, #_version_history").Parent().Remove()
	article.Find("#_see_also").Parent().Each(func(_ int, section *goquery.Selection) {
		if count := section.Find("a[href]:not(:empty)").Length(); count == 0 || count > 10 {
			section.Remove()
		}
	})
	// Move past administrative metadata to the extension description.
	if article.Find("#_registered_extension_number").Length() != 0 {
		description := article.Find("#_description")
		if description.Length() == 0 {
			// Some extensions put the description after the proposal metadata.
			description = article.Find("#_extension_proposal")
			metadata := description.Next().ChildrenFiltered(".dlist").First()
			metadata.PrevAll().Remove()
			metadata.Remove()
			description.SetText("Description")
		}
		description.Parent().PrevAllFiltered(".sect1").Remove()
	}

	// Asciidoctor uses a two-cell layout table for notes and warnings.
	article.Find(".admonitionblock").Each(func(_ int, note *goquery.Selection) {
		label, _ := note.Find(".icon i").Attr("title")
		content, err := note.Find("td.content").Html()
		if err == nil {
			note.ReplaceWithHtml("<blockquote><strong>" + html.EscapeString(label) + "</strong>" + content + "</blockquote>")
		}
	})
}

func prepareSidebars(article *goquery.Selection) {
	article.Find(".sidebarblock").Each(func(_ int, block *goquery.Selection) {
		title := block.Find(".title").First()
		label := title.Text()
		switch label {
		case "Valid Usage (Implicit)", "Structure Chaining":
			block.Remove()
		case "Valid Usage":
			// A single draw command can have hundreds of rules.
			if title.NextAll().Length() == 0 {
				block.Remove()
			} else if block.Find(".vuid").Length() > 8 {
				block.ReplaceWithHtml(`<p><a href="#_description">View all valid usage rules</a></p>`)
			}
		case "Command Properties":
			// A five-column table wraps poorly in the hover popup.
			headers := block.Find("th")
			values := block.Find("td")
			if headers.Length() > 0 && headers.Length() == values.Length() {
				var list strings.Builder
				headers.Each(func(i int, header *goquery.Selection) {
					value := values.Eq(i)
					value.Find("br").ReplaceWithHtml(", ")
					fmt.Fprintf(&list, "<li><strong>%s</strong> %s</li>", html.EscapeString(header.Text()), html.EscapeString(strings.TrimSpace(value.Text())))
				})
				block.Find("table").ReplaceWithHtml("<ul>" + list.String() + "</ul>")
			}
		case "Return Codes":
			block.Find("dd").Each(func(_ int, dd *goquery.Selection) {
				codes := dd.Find("li").Map(func(_ int, li *goquery.Selection) string {
					return "<code>" + html.EscapeString(strings.TrimSpace(li.Text())) + "</code>"
				})
				if len(codes) != 0 {
					dd.SetHtml("<p>" + strings.Join(codes, ", ") + "</p>")
				}
			})
		}
		title.ReplaceWithHtml("<h3>" + html.EscapeString(label) + "</h3>")
	})
	article.Find("a:empty, .vuid + br, .vuid, script, style").Remove()
	article.Find(".sect1 > h2, .sect2 > h3").Each(func(_ int, h *goquery.Selection) {
		if strings.TrimSpace(h.NextAll().Text()) == "" || (h.Is("#_description") && h.Next().Children().First().Is(".sidebarblock")) {
			h.Remove()
		}
	})
}

func prepareCode(article *goquery.Selection) {
	article.Find("svg[aria-label]").Each(func(_ int, svg *goquery.Selection) {
		label, _ := svg.Attr("aria-label")
		svg.ReplaceWithHtml("<code>" + html.EscapeString(label) + "</code>")
	})
	article.Find(".listingblock[id] pre code[data-lang=c]").Each(func(_ int, code *goquery.Selection) {
		// Khronos aligns parameter names in very wide columns. Fit the
		// declaration in the hover while keeping its indentation.
		lines := strings.Split(code.Text(), "\n")
		for i, line := range lines {
			text := strings.TrimLeft(line, " \t")
			if !strings.ContainsAny(text, "\"'") {
				lines[i] = line[:len(line)-len(text)] + strings.Join(strings.Fields(text), " ")
			}
		}
		code.SetText(strings.Join(lines, "\n")).SetAttr("class", "language-c")
	})
}
