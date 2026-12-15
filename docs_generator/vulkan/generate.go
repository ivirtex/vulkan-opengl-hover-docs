package vulkan

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type Options struct {
	Path, Version, Archive string
	Verbose, SkipCurrent   bool
}

// Generate converts a local archive or builds the selected Vulkan release.
func Generate(ctx context.Context, opts Options) error {
	path, version, archive := opts.Path, opts.Version, opts.Archive
	if version == "" && archive == "" {
		latest, err := latestVersion(ctx)
		if err != nil {
			return err
		}
		version = latest
	} else if !releaseVersion.MatchString(version) {
		return fmt.Errorf("provide --spec-version in major.minor.patch format")
	}

	if opts.SkipCurrent && current(path, version) {
		fmt.Printf("Already at Vulkan %s\n", version)
		return nil
	}
	if archive == "" {
		dir, err := os.MkdirTemp("", "vulkan-hover-*")
		if err != nil {
			return err
		}
		defer os.RemoveAll(dir)
		archive, err = build(ctx, dir, version)
		if err != nil {
			return err
		}
	}
	f, err := os.Open(archive)
	if err != nil {
		return err
	}
	defer f.Close()
	docs, err := readPages(f, opts.Verbose)
	if err != nil {
		return err
	}
	// Vulkan 1.4.371 has 3,590 pages, 484 aliases and 4,678 enum values.
	if len(docs.pages) < 3500 || len(docs.aliases) < 450 || len(docs.values) < 4600 {
		return fmt.Errorf("incomplete Vulkan build (%d pages, %d aliases, %d enum values)", len(docs.pages), len(docs.aliases), len(docs.values))
	}
	return docs.save(path, version)
}

func current(dir, version string) bool {
	last, err := os.ReadFile(filepath.Join(dir, ".last_update"))
	if err != nil || strings.TrimSpace(string(last)) != version {
		return false
	}
	for _, name := range []string{"aliases.json", "enum-values.json", "pages/VK_HEADER_VERSION.md"} {
		if info, err := os.Stat(filepath.Join(dir, name)); err != nil || !info.Mode().IsRegular() {
			return false
		}
	}
	return true
}

// Check the selected release against the declarations before writing anything.
var (
	apiVersion   = regexp.MustCompile(`#define\s+VK_HEADER_VERSION_COMPLETE\s+VK_MAKE_API_VERSION\(0,\s*(\d+),\s*(\d+),\s*VK_HEADER_VERSION\)`)
	patchVersion = regexp.MustCompile(`#define\s+VK_HEADER_VERSION\s+(\d+)`)
)

func (docs snapshot) save(dir, version string) error {
	api := apiVersion.FindStringSubmatch(docs.pages["VK_HEADER_VERSION_COMPLETE"])
	patch := patchVersion.FindStringSubmatch(docs.pages["VK_HEADER_VERSION"])
	if api == nil || patch == nil {
		return fmt.Errorf("cannot determine published Vulkan header version")
	}
	if actual := api[1] + "." + api[2] + "." + patch[1]; actual != version {
		return fmt.Errorf("requested Vulkan %s but built %s", version, actual)
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	// Only prune stale Markdown in a previous generator output directory.
	marker := filepath.Join(dir, ".last_update")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	if len(entries) > 0 {
		if _, err := os.Stat(marker); err != nil {
			return fmt.Errorf("refusing to overwrite non-generated directory %s: %w", dir, err)
		}
	}
	pagesDir := filepath.Join(dir, "pages")
	if err := os.MkdirAll(pagesDir, 0755); err != nil {
		return err
	}
	entries, err = os.ReadDir(pagesDir)
	if err != nil {
		return err
	}
	for name, markdown := range docs.pages {
		if err := os.WriteFile(filepath.Join(pagesDir, name+".md"), []byte(markdown), 0644); err != nil {
			return err
		}
	}
	for file, index := range map[string]map[string]string{"aliases.json": docs.aliases, "enum-values.json": docs.values} {
		data, err := json.MarshalIndent(index, "", "  ")
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, file), append(data, '\n'), 0644); err != nil {
			return err
		}
	}
	for _, entry := range entries {
		name, md := strings.CutSuffix(entry.Name(), ".md")
		if _, keep := docs.pages[name]; md && !keep && entry.Type().IsRegular() {
			if err := os.Remove(filepath.Join(pagesDir, entry.Name())); err != nil {
				return err
			}
		}
	}
	if err := os.WriteFile(marker, []byte(version+"\n"), 0644); err != nil {
		return err
	}
	fmt.Printf("Vulkan %s: %d pages, %d aliases, %d enum values\n", version, len(docs.pages), len(docs.aliases), len(docs.values))
	return nil
}
