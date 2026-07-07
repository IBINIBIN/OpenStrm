package cmd

import (
	"fmt"
	"text/tabwriter"

	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all tasks",
	RunE: func(cmd *cobra.Command, args []string) error {
		tasks, err := eng.TaskStore().List()
		if err != nil {
			return fmt.Errorf("list tasks: %w", err)
		}

		w := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "ID\tNAME\tSOURCE\tOUTPUT\tINCR\tDEL\tENABLED")

		for _, t := range tasks {
			incr := boolToCheck(t.Incremental)
			sync := boolToCheck(t.SyncDelete)
			ena := boolToCheck(t.Enabled)
			fmt.Fprintf(w, "%d\t%s\t%s\t%s\t%s\t%s\t%s\n",
				t.ID, truncate(t.Name, 20), truncate(t.SourcePath, 20),
				truncate(t.OutputPath, 20), incr, sync, ena)
		}

		return w.Flush()
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}

func boolToCheck(b bool) string {
	if b {
		return "✓"
	}
	return "✗"
}

func truncate(s string, max int) string {
	if len(s) > max {
		return s[:max-3] + "..."
	}
	return s
}
