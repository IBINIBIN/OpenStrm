// cmd/delete.go
package cmd

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
)

var deleteYes bool

var deleteCmd = &cobra.Command{
	Use:   "delete <id>",
	Short: "Delete a task",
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

		if !deleteYes {
			fmt.Fprintf(cmd.OutOrStdout(), "Delete task %q (id: %d)? [y/N]: ", task.Name, id)
			var response string
			fmt.Scanln(&response)
			if response != "y" && response != "Y" {
				fmt.Fprintln(cmd.OutOrStdout(), "Aborted.")
				return nil
			}
		}

		if err := eng.TaskStore().Delete(id); err != nil {
			return fmt.Errorf("delete task: %w", err)
		}

		fmt.Fprintln(cmd.OutOrStdout(), "Task deleted.")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(deleteCmd)
	deleteCmd.Flags().BoolVarP(&deleteYes, "yes", "y", false, "skip confirmation prompt")
}
