package cmd

import (
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
)

var editFlags struct {
	name         string
	source       string
	output       string
	template     string
	templateVars string
	extensions   string
	minSize      int64
	companion    string
	noIncr       bool
	noSync       bool
	noIncrSet    bool
	noSyncSet    bool
}

var editCmd = &cobra.Command{
	Use:   "edit <id>",
	Short: "Edit an existing task",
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

		// 只更新显式传入的字段
		if cmd.Flags().Changed("name") {
			task.Name = editFlags.name
		}
		if cmd.Flags().Changed("source") {
			task.SourcePath = editFlags.source
		}
		if cmd.Flags().Changed("output") {
			task.OutputPath = editFlags.output
		}
		if cmd.Flags().Changed("template") {
			task.StrmTemplate = editFlags.template
		}
		if cmd.Flags().Changed("template-vars") {
			vars := map[string]string{}
			if err := json.Unmarshal([]byte(editFlags.templateVars), &vars); err != nil {
				return fmt.Errorf("invalid --template-vars JSON: %w", err)
			}
			task.TemplateVars = vars
		}
		if cmd.Flags().Changed("extensions") {
			task.FilterExtensions = splitCSV(editFlags.extensions)
		}
		if cmd.Flags().Changed("min-size") {
			task.MinSizeMB = editFlags.minSize
		}
		if cmd.Flags().Changed("companion") {
			task.CompanionFiles = splitCSV(editFlags.companion)
		}
		if cmd.Flags().Changed("no-incremental") {
			task.Incremental = !editFlags.noIncr
		}
		if cmd.Flags().Changed("no-sync-delete") {
			task.SyncDelete = !editFlags.noSync
		}

		if err := eng.TaskStore().Update(task); err != nil {
			return fmt.Errorf("update task: %w", err)
		}

		fmt.Fprintf(cmd.OutOrStdout(), "Task %q updated (id: %d)\n", task.Name, id)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(editCmd)

	editCmd.Flags().StringVar(&editFlags.name, "name", "", "task name")
	editCmd.Flags().StringVar(&editFlags.source, "source", "", "source directory")
	editCmd.Flags().StringVar(&editFlags.output, "output", "", "output directory")
	editCmd.Flags().StringVar(&editFlags.template, "template", "", "strm content template")
	editCmd.Flags().StringVar(&editFlags.templateVars, "template-vars", "", "template variables as JSON")
	editCmd.Flags().StringVar(&editFlags.extensions, "extensions", "", "comma-separated media extensions")
	editCmd.Flags().Int64Var(&editFlags.minSize, "min-size", 0, "minimum file size in MB")
	editCmd.Flags().StringVar(&editFlags.companion, "companion", "", "comma-separated companion extensions")
	editCmd.Flags().BoolVar(&editFlags.noIncr, "no-incremental", false, "disable incremental mode")
	editCmd.Flags().BoolVar(&editFlags.noSync, "no-sync-delete", false, "disable sync delete")
}
