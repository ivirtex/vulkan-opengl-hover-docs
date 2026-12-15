package opengl

import (
	"archive/tar"
	"bytes"
	"encoding/xml"
	"reflect"
	"strings"
	"testing"
)

func TestLatestDesktopProfiles(t *testing.T) {
	var r registry
	if err := xml.Unmarshal([]byte(`<registry>
 <feature api="gl" number="4.10"><require><enum name="GL_FUTURE"/><command name="glRestored"/></require></feature>
 <feature api="gl" number="1.0"><require><command name="glBegin"/><command name="glRestored"/><enum name="GL_KEEP"/></require></feature>
 <feature api="gl" number="3.2"><remove profile="core"><command name="glBegin"/><command name="glRestored"/></remove></feature>
 <feature api="gl" number="4.6">
  <require profile="compatibility"><enum name="GL_LEGACY"/><command name="glLegacy"/></require>
  <require><command name="glSpecializeShader"/><enum name="GL_KEEP"/></require>
 </feature>
 <feature api="gl" number="4.7"><require><command name="glFuture"/></require></feature>
 <feature api="gles2" number="9.0"><require><command name="glES"/></require></feature>
 </registry>`), &r); err != nil {
		t.Fatal(err)
	}
	api, err := r.desktop()
	if err != nil || api.version != "4.10" || !reflect.DeepEqual(api.core, map[string]string{"GL_KEEP": "1.0", "glSpecializeShader": "4.6", "glFuture": "4.7", "GL_FUTURE": "4.10", "glRestored": "4.10"}) {
		t.Fatalf("%v: %v", api, err)
	}
	if !reflect.DeepEqual(api.legacy, map[string]string{"glBegin": "1.0", "glLegacy": "4.6"}) {
		t.Fatalf("incorrect legacy functions: %v", api.legacy)
	}
}

func TestRejectInvalidDesktopVersion(t *testing.T) {
	for _, f := range []feature{{API: "gles2", Number: "3.2"}, {API: "gl", Number: "4.7-beta"}} {
		if _, err := (registry{Features: []feature{f}}).desktop(); err == nil {
			t.Fatal("accepted invalid or missing desktop version")
		}
	}
}

func archive(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	for name, text := range files {
		if err := tw.WriteHeader(&tar.Header{Name: name, Size: int64(len(text))}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestGroupedReferences(t *testing.T) {
	refs, err := readReferences(archive(t, map[string]string{
		"LICENSES/LicenseRef-FreeB.txt": "License",
		"gl4/html/glUniform.xhtml": `<html><head><script src="unused"/></head><body>
  <div class="refnamediv"><p>glUniform — Update uniforms</p></div>
  <div class="refsynopsisdiv"><strong class="fsfunc">glUniform4fv</strong></div>
  <div id="parameters"><dl>
   <dt><em class="parameter"><code>value</code></em></dt><dd><p>Values to load.</p></dd>
   <dt><em class="parameter"><code>transpose</code></em></dt><dd><p>For matrices.</p></dd>
  </dl></div>
  <div id="description"><dl>
   <dt><code class="constant">GL_EXAMPLE</code></dt><dd><p>A flag.</p></dd>
  </dl></div>
  <div id="errors"><p><code>GL_INVALID_OPERATION</code> on mismatch.</p></div>
  <div id="Copyright"><p>Page notice</p></div></body></html>`,
	}), desktop{version: "4.7"})
	if err != nil {
		t.Fatal(err)
	}
	var c command
	err = xml.Unmarshal([]byte(`<command><proto>void <name>glUniform4dv</name></proto>
 <param>const <ptype>GLdouble</ptype> *<name>value</name></param></command>`), &c)
	if err != nil {
		t.Fatal(err)
	}
	p := refs.lookup(c.Proto.Name)
	if p == nil || p.notice != "Page notice" || refs.lookup("glUniformUnrelated") != nil {
		t.Fatal("unexpected family mapping")
	}
	md := functionMarkdown(c, "4.0", p)
	for _, part := range []string{"glUniform.xhtml", "void glUniform4dv(const GLdouble *value);", "Values to load.", "`GL_INVALID_OPERATION`"} {
		if !strings.Contains(md, part) {
			t.Fatalf("missing %s in %s", part, md)
		}
	}
	if strings.Contains(md, "transpose") {
		t.Fatalf("unrelated parameter in %s", md)
	}
	md = refs.constantMarkdown(token{Name: "GL_EXAMPLE", Value: "0xFFFFFFFFFFFFFFFF"}, "4.1", nil)
	if !strings.Contains(md, "A flag.") || !strings.Contains(md, "GL_EXAMPLE = 0xFFFFFFFFFFFFFFFF") {
		t.Fatal(md)
	}
}

func TestRejectIncompleteReferenceArchive(t *testing.T) {
	for _, files := range []map[string]string{
		{},
		{"LICENSES/LicenseRef-FreeB.txt": "License", "gl4/html/glClear.xhtml": "<body>missing page</body>"},
	} {
		if _, err := readReferences(archive(t, files), desktop{}); err == nil {
			t.Fatal("accepted incomplete reference archive")
		}
	}
}

func TestCompatibilityPages(t *testing.T) {
	api := desktop{version: "4.7", legacy: map[string]string{"glBegin": "1.0"}}
	refs, err := readReferences(archive(t, map[string]string{
		"LICENSES/LicenseRef-FreeB.txt": "License",
		"gl2.1/xhtml/glEnd.xml":         "<body></body>",
		"gl2.1/xhtml/glBegin.xml": `<body>
			<div class="refnamediv"><p>glBegin — Draw primitives</p></div>
			<div class="refsynopsisdiv"><strong class="fsfunc">glBegin</strong><strong class="fsfunc">glClear</strong></div>
			<div class="refsect1"><a id="description"></a><p>Use <code class="constant">GL_TRIANGLES</code>.</p></div>
			<div class="refsect1"><a id="errors"></a><p>Invalid mode.</p></div>
			<div class="refsect1"><a id="Copyright"></a><p>Legacy notice</p></div></body>`,
	}), api)
	if err != nil {
		t.Fatal(err)
	}
	p := refs.lookup("glBegin")
	if p == nil || p.url != legacyURL+"glBegin.xml" || p.notice != "Legacy notice" || len(p.errors) != 1 || !strings.Contains(p.description, "GL_TRIANGLES") {
		t.Fatalf("incorrect legacy page: %+v", p)
	}
	if refs.lookup("glClear") != nil || len(refs.mentions) > 0 {
		t.Fatal("legacy details leaked into core documentation")
	}
	if !strings.HasSuffix(refs.lookup("glSpecializeShader").url, "glspec47.core.pdf") {
		t.Fatal("stale core specification link")
	}
}
