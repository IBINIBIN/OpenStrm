package cmd

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

var showCmd = &cobra.Command{
	Use:   "show <id>",
	Short: "Show task details",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid task id: %s", args[0])
		}

		task, err := eng.TaskStore().Get(id)
		if err != nil {
			return fmt.Errorf("task %d not found", id)
		}

		vars := make([]string, 0, len(task.TemplateVars))
		for k, v := range task.TemplateVars {
			vars = append(vars, fmt.Sprintf("%s=%s", k, v))
		}

		out := cmd.OutOrStdout()
		fmt.Fprintf(out, "Name:         %s\n", task.Name)
		fmt.Fprintf(out, "Source:       %s\n", task.SourcePath)
		fmt.Fprintf(out, "Output:       %s\n", task.OutputPath)
		fmt.Fprintf(out, "Template:     %s\n", task.StrmTemplate)
		fmt.Fprintf(out, "TemplateVars: %s\n", strings.Join(vars, ", "))
		fmt.Fprintf(out, "Extensions:   %s\n", strings.Join(task.FilterExtensions, ", "))
		fmt.Fprintf(out, "MinSize:      %d MB\n", task.MinSizeMB)
		fmt.Fprintf(out, "Companion:    %s\n", strings.Join(task.CompanionFiles, ", "))
		fmt.Fprintf(out, "Incremental:  %v\n", task.Incremental)
		fmt.Fprintf(out, "SyncDelete:   %v\n", task.SyncDelete)
		fmt.Fprintf(out, "Enabled:      %v\n", task.Enabled)
		fmt.Fprintf(out, "Created:      %s\n", task.CreatedAt.Format("2006-01-02 15:04"))
		fmt.Fprintf(out, "Updated:      %s\n", task.UpdatedAt.Format("2006-01-02 15:04"))
		return nil
	},
}

func init() {
	rootCmd.AddCommand(showCmd)
}
