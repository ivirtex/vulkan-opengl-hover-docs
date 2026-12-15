package cmd

import (
	"docs_generator/opengl"
	"github.com/spf13/cobra"
)

func init() {
	var opts opengl.Options
	cmd := &cobra.Command{
		Use:   "opengl",
		Short: "Build desktop OpenGL core and legacy function hovers from Khronos sources",
		Args:  cobra.NoArgs,
		RunE:  func(cmd *cobra.Command, args []string) error { return opengl.Generate(cmd.Context(), opts) },
	}
	flags := cmd.Flags()
	flags.StringVarP(&opts.Path, "path", "p", "docs/opengl", "Directory for OpenGL indexes")
	flags.StringVar(&opts.Registry, "registry", "", "Local OpenGL-Registry Git repository (default: fetch from Khronos)")
	flags.StringVar(&opts.Refpages, "refpages", "", "Local OpenGL-Refpages Git repository (default: fetch from Khronos)")
	rootCmd.AddCommand(cmd)
}
