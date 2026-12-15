package vulkan

import (
	"archive/tar"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStableTag(t *testing.T) {
	version, err := stableTag("a\trefs/tags/v1.5.0-rc1\nb\trefs/tags/v1.4.371\nc\trefs/tags/v1.4.99\n")
	if err != nil || version != "1.4.371" {
		t.Fatalf("unexpected release %q: %v", version, err)
	}
	if _, err := stableTag("a\trefs/tags/vulkan-sdk-1.4.371.0"); err == nil {
		t.Fatal("accepted SDK tag")
	}
}

const example = `<body class="manpage">
<div id="header"><h1>VkExample(3) Manual Page</h1>
<h2 id="_name">Name</h2><div class="sectionbody"><p>VkExample - A sample type</p></div></div>
<div id="content"><script>hideLoadableContent();</script>
<div class="sect1"><h2 id="_c_specification">C Specification</h2>
<div class="listingblock" id="VkExample"><pre><code data-lang="c">typedef int    VkExample;</code></pre></div></div>
<div class="sect1"><h2 id="_members"><a href="#_members"></a>Members</h2>
<ul><li><p><code>size</code> uses <a href="VkBuffer.html">VkBuffer</a></p></li></ul></div>
<div class="sect1"><h2 id="_description">Description</h2><div>
<p><a href="#memory-allocation">Allocation</a> \(\frac{1}{w}\)</p>
<div class="sidebarblock"><div class="content"><div class="title">Valid Usage</div>
<p><span class="vuid">VUID-1</span><br>Size <strong>must</strong> be positive.</p></div></div>
</div></div>
<div class="sect1"><h2 id="_document_notes">Document Notes</h2></div>
<div class="sect1"><h2 id="_copyright">Copyright</h2></div>
</div></body>`

func TestRender(t *testing.T) {
	md, err := render("VkExample", strings.NewReader(example))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"[**VkExample**](" + pagesURL + "VkExample.html) — A sample type",
		"```c\ntypedef int VkExample;\n```", "## Members", "- `size` uses",
		"[VkBuffer](" + pagesURL + "VkBuffer.html)",
		"[Allocation](" + specURL + "#memory-allocation)", "`\\frac{1}{w}`",
		"### Valid Usage", "Size **must** be positive.",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("missing %q in %s", want, md)
		}
	}
	for _, unwanted := range []string{"Manual Page", "hideLoadableContent", "VUID-", "Document Notes", "Copyright", "[](", "](#"} {
		if strings.Contains(md, unwanted) {
			t.Errorf("unexpected %q in %s", unwanted, md)
		}
	}
	if _, err := render("VkWrong", strings.NewReader(example)); err == nil {
		t.Error("accepted a different page")
	}
	if _, err := render("VkExample", strings.NewReader("<html></html>")); err == nil {
		t.Error("accepted non-reference content")
	}
}

func TestReadPages(t *testing.T) {
	for _, target := range []string{"VkExample.html", "VkMissing.html", "../VkExample.html"} {
		var buf bytes.Buffer
		w := tar.NewWriter(&buf)
		const registry = "<registry/>"
		if err := w.WriteHeader(&tar.Header{Name: "xml/vk.xml", Size: int64(len(registry))}); err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(registry)); err != nil {
			t.Fatal(err)
		}
		// The alias can come before the canonical page in the archive.
		if err := w.WriteHeader(&tar.Header{Name: "./VkExampleEXT.html", Typeflag: tar.TypeSymlink, Linkname: target}); err != nil {
			t.Fatal(err)
		}
		if err := w.WriteHeader(&tar.Header{Name: "./VkExample.html", Size: int64(len(example))}); err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(example)); err != nil {
			t.Fatal(err)
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		docs, err := readPages(&buf, false)
		if target != "VkExample.html" {
			if err == nil {
				t.Errorf("accepted invalid alias target %s", target)
			}
		} else if err != nil || docs.aliases["VkExampleEXT"] != "VkExample" || len(docs.pages) != 1 {
			t.Fatalf("unexpected snapshot: %v, %v", docs, err)
		}
	}
}

func TestSave(t *testing.T) {
	dir := t.TempDir()
	docs := snapshot{
		pages: map[string]string{
			"VK_HEADER_VERSION":          "#define VK_HEADER_VERSION 371",
			"VK_HEADER_VERSION_COMPLETE": "#define VK_HEADER_VERSION_COMPLETE VK_MAKE_API_VERSION(0, 1, 4, VK_HEADER_VERSION)",
			"VkExample":                  "test",
			"VkOld":                      "obsolete",
		},
		aliases: map[string]string{"VkExampleEXT": "VkExample"},
		values:  map[string]string{"VK_SAMPLE": "sample hover"},
	}
	if err := docs.save(dir, "1.4.371"); err != nil {
		t.Fatal(err)
	}
	delete(docs.pages, "VkOld")
	if err := docs.save(dir, "1.4.372"); err == nil {
		t.Fatal("saved a snapshot with the wrong version")
	}
	check := func(name, want string) {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil || !strings.Contains(string(data), want) {
			t.Fatalf("%s: got %q, %v", name, data, err)
		}
	}
	check("pages/VkOld.md", "obsolete")
	check("pages/VkExample.md", "test")
	check(".last_update", "1.4.371\n")
	check("aliases.json", `"VkExampleEXT": "VkExample"`)
	check("enum-values.json", `"VK_SAMPLE": "sample hover"`)
	if !current(dir, "1.4.371") || current(dir, "1.4.372") {
		t.Fatal("incorrect snapshot version detection")
	}
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("keep"), 0644); err != nil {
		t.Fatal(err)
	}
	docs.pages["VK_HEADER_VERSION"] = "#define VK_HEADER_VERSION 372"
	if err := docs.save(dir, "1.4.372"); err != nil {
		t.Fatal(err)
	}
	check(".last_update", "1.4.372\n")
	check("README.md", "keep")
	if _, err := os.Stat(filepath.Join(dir, "pages", "VkOld.md")); !os.IsNotExist(err) {
		t.Fatal("stale page survived update")
	}
	if err := os.Remove(filepath.Join(dir, "pages", "VK_HEADER_VERSION.md")); err != nil {
		t.Fatal(err)
	}
	if current(dir, "1.4.372") {
		t.Fatal("accepted a snapshot missing its header page")
	}
}
