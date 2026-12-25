// Package cli provides the output and discovery contract for life integrations.
package cli

import (
	"encoding/json"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"io"
)

func Error(w io.Writer, err error) {
	json.NewEncoder(w).Encode(map[string]any{"version": 1, "error": err.Error()})
}
func Result(c *cobra.Command, data any) error {
	return json.NewEncoder(c.OutOrStdout()).Encode(map[string]any{"version": 1, "command": c.CommandPath(), "data": data})
}
func Root(groups ...*cobra.Command) *cobra.Command {
	root := &cobra.Command{Use: "life", Short: "Manage everyday life from your terminal", SilenceErrors: true, SilenceUsage: true}
	root.CompletionOptions.DisableDefaultCmd = true
	d := &cobra.Command{Use: "describe", Short: "List integration commands, flags and effects as JSON", Args: cobra.NoArgs}
	d.Flags().Bool("json", true, "JSON output (default)")
	d.RunE = func(c *cobra.Command, _ []string) error {
		var entries []map[string]any
		var visit func(*cobra.Command)
		visit = func(cmd *cobra.Command) {
			if cmd.Runnable() {
				flags := map[string]any{}
				collect := func(f *pflag.Flag) {
					if f.Name != "help" {
						flags[f.Name] = map[string]string{"type": f.Value.Type(), "default": f.DefValue, "description": f.Usage}
					}
				}
				cmd.LocalFlags().VisitAll(collect)
				cmd.InheritedFlags().VisitAll(collect)
				entries = append(entries, map[string]any{"usage": cmd.UseLine(), "description": cmd.Short, "effect": cmd.Annotations["effect"], "flags": flags})
			}
			for _, sub := range cmd.Commands() {
				visit(sub)
			}
		}
		for _, g := range groups {
			visit(g)
		}
		return Result(c, entries)
	}
	root.AddCommand(groups...)
	root.AddCommand(d)
	return root
}
