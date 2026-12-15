package vulkan

import (
	"archive/tar"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

const repository = "https://github.com/KhronosGroup/Vulkan-Docs.git"

var releaseVersion = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+$`)
var imageDigest = regexp.MustCompile(`(?m)^image:\s+(khronosgroup/docker-images@sha256:[0-9a-f]{64})\s*$`)

func latestVersion(ctx context.Context) (string, error) {
	cmd := exec.CommandContext(ctx, "git", "ls-remote", "--refs", "--tags", "--sort=-v:refname", repository, "v[0-9]*")
	cmd.Stderr = os.Stderr
	tags, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("list Vulkan-Docs releases: %w", err)
	}
	return stableTag(string(tags))
}

// git ls-remote sorts by descending version. Ignore SDK and preview tags.
func stableTag(tags string) (string, error) {
	for _, line := range strings.Split(tags, "\n") {
		_, version, ok := strings.Cut(strings.TrimSpace(line), "refs/tags/v")
		if ok && releaseVersion.MatchString(version) {
			return version, nil
		}
	}
	return "", fmt.Errorf("no stable Vulkan-Docs release found")
}

// Pass Git's archive into a disposable container. This preserves Unix modes
// and keeps the checkout, credentials and output directory off its filesystem.
func build(ctx context.Context, dir, version string) (string, error) {
	repo := filepath.Join(dir, "Vulkan-Docs")
	clone := exec.CommandContext(ctx, "git", "clone", "--bare", "--depth=1", "--branch", "v"+version, repository, repo)
	clone.Stderr = os.Stderr
	if err := clone.Run(); err != nil {
		return "", fmt.Errorf("clone Vulkan-Docs v%s: %w", version, err)
	}
	// Match the toolchain selected by Khronos's scripts/runDocker.
	ci, err := exec.CommandContext(ctx, "git", "-C", repo, "show", "HEAD:.gitlab-ci.yml").Output()
	if err != nil {
		return "", fmt.Errorf("read Khronos build configuration: %w", err)
	}
	match := imageDigest.FindSubmatch(ci)
	if match == nil {
		return "", fmt.Errorf("missing Khronos image digest in .gitlab-ci.yml")
	}
	source := filepath.Join(dir, "source.tar")
	archive := exec.CommandContext(ctx, "git", "-C", repo, "archive", "--output="+source, "HEAD")
	archive.Stderr = os.Stderr
	if err := archive.Run(); err != nil {
		return "", fmt.Errorf("archive Vulkan-Docs: %w", err)
	}
	input, err := os.Open(source)
	if err != nil {
		return "", err
	}
	defer input.Close()
	output, err := os.Create(filepath.Join(dir, "pages.tar"))
	if err != nil {
		return "", err
	}
	defer output.Close()

	image := string(match[1])
	fmt.Printf("Building Vulkan %s with %s\n", version, image)
	const script = `set -eu
tar -xf -
./makeSpec -spec all -j"$1" TRANSLATEMATH=true manhtmlpages >build.log 2>&1 || { tail -100 build.log >&2; exit 1; }
tar -cf - xml/vk.xml -C gen/out/man/html .`
	jobs := fmt.Sprint(min(12, runtime.NumCPU()))
	docker := exec.CommandContext(ctx, "docker", "run", "--rm", "-i", "--network=none",
		"--workdir", "/vulkan", image, "sh", "-c", script, "build", jobs)
	docker.Stdin, docker.Stdout, docker.Stderr = input, output, os.Stderr
	if err := docker.Run(); err != nil {
		return "", fmt.Errorf("build Vulkan reference pages: %w", err)
	}
	return output.Name(), nil
}

type snapshot struct {
	pages   map[string]string
	aliases map[string]string
	values  map[string]string
}

// Khronos creates relative symlinks for aliases. Read their targets as
// symbol names without extracting the archive or following any links.
func readPages(input io.Reader, verbose bool) (*snapshot, error) {
	r := tar.NewReader(input)
	pages := make(map[string]string)
	aliases := make(map[string]string)
	var registry *enumRegistry
	for {
		h, err := r.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		file := strings.TrimPrefix(h.Name, "./")
		if file == "xml/vk.xml" && h.Typeflag == tar.TypeReg {
			registry, err = readRegistry(r)
			if err != nil {
				return nil, fmt.Errorf("read xml/vk.xml: %w", err)
			}
			continue
		}
		if h.Typeflag == tar.TypeDir || file == "provisional-headers.html" {
			continue
		}
		name, ok := strings.CutSuffix(file, ".html")
		if !ok || !identifier.MatchString(name) {
			return nil, fmt.Errorf("unexpected reference file %q", h.Name)
		}
		if _, exists := pages[name]; exists || aliases[name] != "" {
			return nil, fmt.Errorf("duplicate Vulkan symbol %s", name)
		}
		switch h.Typeflag {
		case tar.TypeSymlink:
			target, ok := strings.CutSuffix(h.Linkname, ".html")
			if !ok || !identifier.MatchString(target) {
				return nil, fmt.Errorf("invalid alias target %q", h.Linkname)
			}
			aliases[name] = target
		case tar.TypeReg:
			if verbose {
				fmt.Println(name)
			}
			p, err := render(name, r)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", name, err)
			}
			pages[name] = p
		default:
			return nil, fmt.Errorf("unexpected archive entry %q", h.Name)
		}
	}
	for alias, target := range aliases {
		if _, ok := pages[target]; !ok {
			return nil, fmt.Errorf("alias %s has missing target %s", alias, target)
		}
	}
	if registry == nil {
		return nil, fmt.Errorf("archive missing xml/vk.xml, rebuild it with the matching Vulkan registry")
	}
	values, err := registry.hovers(pages)
	if err != nil {
		return nil, err
	}
	return &snapshot{pages: pages, aliases: aliases, values: values}, nil
}
