package cmd

import (
	"docs_generator/vulkan"
	"github.com/spf13/cobra"
)

func init() {
	var opts vulkan.Options
	cmd := &cobra.Command{
		Use:     "vulkan",
		Aliases: []string{"generate"},
		Short:   "Build Vulkan-Docs and convert its reference pages to Markdown",
		Args:    cobra.NoArgs,
		RunE:    func(cmd *cobra.Command, args []string) error { return vulkan.Generate(cmd.Context(), opts) },
	}
	flags := cmd.Flags()
	flags.StringVarP(&opts.Path, "path", "p", "docs/vulkan", "Directory for Vulkan pages and indexes")
	flags.BoolVarP(&opts.Verbose, "verbose", "v", false, "Log individual pages")
	flags.StringVar(&opts.Version, "spec-version", "", "Vulkan version to build (default: latest stable tag)")
	flags.BoolVar(&opts.SkipCurrent, "skip-current", false, "Skip the build if the output already has this version")
	flags.StringVar(&opts.Archive, "archive", "", "Read a local manhtmlpages tar instead of building with Docker")
	rootCmd.AddCommand(cmd)
}
