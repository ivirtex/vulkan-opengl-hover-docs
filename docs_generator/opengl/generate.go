package opengl

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type Options struct {
	Path, Registry, Refpages string
}

func glGit(ctx context.Context, args ...string) ([]byte, error) {
	c := exec.CommandContext(ctx, "git", args...)
	c.Stderr = os.Stderr
	return c.Output()
}

// Generate builds the OpenGL indexes from local or shallow-cloned repositories.
func Generate(ctx context.Context, opts Options) error {
	dir := opts.Path
	temp, err := os.MkdirTemp("", "opengl-hover-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temp)
	var repos, shas []string
	for _, source := range []struct{ name, path string }{
		{"Registry", opts.Registry},
		{"Refpages", opts.Refpages},
	} {
		name, repo := source.name, source.path
		if repo == "" {
			repo = filepath.Join(temp, name)
			url := "https://github.com/KhronosGroup/OpenGL-" + name + ".git"
			if _, err := glGit(ctx, "clone", "--bare", "--depth=1", url, repo); err != nil {
				return err
			}
		}
		sha, err := glGit(ctx, "-C", repo, "rev-parse", "HEAD")
		if err != nil {
			return err
		}
		repos = append(repos, repo)
		shas = append(shas, strings.TrimSpace(string(sha)))
	}
	registry, err := glGit(ctx, "-C", repos[0], "show", shas[0]+":xml/gl.xml")
	if err != nil {
		return err
	}
	archive, err := glGit(ctx, "-C", repos[1], "-c", "core.autocrlf=false", "archive", shas[1], "gl4/html", "gl2.1/xhtml", "LICENSES/LicenseRef-FreeB.txt")
	if err != nil {
		return err
	}
	bundle, err := Build(registry, archive)
	if err != nil {
		return err
	}
	fmt.Printf("OpenGL %s: %d core functions, %d legacy functions, %d core constants\n", bundle.Version, len(bundle.Functions)-bundle.LegacyCount, bundle.LegacyCount, len(bundle.Constants))
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	// Keep the source revisions and adaptation date of the last meaningful
	// change. Unrelated commits (e.g. OpenGL ES edits) need no release.
	files := map[string]string{".last_update": bundle.Version + "\n"}
	changed := existing(filepath.Join(dir, ".last_update")) != files[".last_update"]
	for name, index := range map[string]map[string]string{"functions.json": bundle.Functions, "constants.json": bundle.Constants} {
		b, err := json.MarshalIndent(index, "", "  ")
		if err != nil {
			return err
		}
		files[name] = string(b) + "\n"
		if existing(filepath.Join(dir, name)) != files[name] {
			changed = true
		}
	}
	old := existing(filepath.Join(dir, "NOTICE.txt"))
	_, body, _ := strings.Cut(old, "\n\n")
	if !changed && body == bundle.Notice {
		return nil
	}
	files["NOTICE.txt"] = fmt.Sprintf("Adapted and abridged as Markdown by ivirtex and contributors on %s.\nOpenGL-Registry %s\nOpenGL-Refpages %s\n\n%s", time.Now().UTC().Format(time.DateOnly), shas[0], shas[1], bundle.Notice)
	for _, name := range []string{"functions.json", "constants.json", "NOTICE.txt", ".last_update"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(files[name]), 0644); err != nil {
			return err
		}
	}
	return nil
}

func existing(path string) string {
	data, _ := os.ReadFile(path)
	return strings.ReplaceAll(string(data), "\r\n", "\n")
}
