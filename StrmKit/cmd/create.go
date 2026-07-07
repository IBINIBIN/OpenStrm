package cmd

import (
	"encoding/json"
	"fmt"
	"strings"

	"strmkit/engine"

	"github.com/spf13/cobra"
)

var createFlags struct {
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
}

var createCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new task",
	RunE: func(cmd *cobra.Command, args []string) error {
		task := &engine.Task{
			Name:             createFlags.name,
			SourcePath:       createFlags.source,
			OutputPath:       createFlags.output,
			StrmTemplate:     createFlags.template,
			FilterExtensions: splitCSV(createFlags.extensions),
			MinSizeMB:        createFlags.minSize,
			CompanionFiles:   splitCSV(createFlags.companion),
			Incremental:      !createFlags.noIncr,
			SyncDelete:       !createFlags.noSync,
			Enabled:          true,
		}

		if createFlags.templateVars != "" {
			if err := json.Unmarshal([]byte(createFlags.templateVars), &task.TemplateVars); err != nil {
				return fmt.Errorf("invalid --template-vars JSON: %w", err)
			}
		} else {
			task.TemplateVars = map[string]string{}
		}

		id, err := eng.TaskStore().Create(task)
		if err != nil {
			return fmt.Errorf("create task: %w", err)
		}

		fmt.Fprintf(cmd.OutOrStdout(), "Task %q created (id: %d)\n", task.Name, id)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(createCmd)

	createCmd.Flags().StringVar(&createFlags.name, "name", "", "task name (required)")
	createCmd.Flags().StringVar(&createFlags.source, "source", "", "source directory (required)")
	createCmd.Flags().StringVar(&createFlags.output, "output", "", "output directory (required)")
	createCmd.Flags().StringVar(&createFlags.template, "template", "{relative_path}", "strm content template")
	createCmd.Flags().StringVar(&createFlags.templateVars, "template-vars", "", "template variables as JSON")
	createCmd.Flags().StringVar(&createFlags.extensions, "extensions", ".mp4,.mkv,.ts,.iso", "comma-separated media extensions")
	createCmd.Flags().Int64Var(&createFlags.minSize, "min-size", 0, "minimum file size in MB")
	createCmd.Flags().StringVar(&createFlags.companion, "companion", ".srt,.ass,.nfo,.jpg", "comma-separated companion extensions")
	createCmd.Flags().BoolVar(&createFlags.noIncr, "no-incremental", false, "disable incremental mode")
	createCmd.Flags().BoolVar(&createFlags.noSync, "no-sync-delete", false, "disable sync delete")

	createCmd.MarkFlagRequired("name")
	createCmd.MarkFlagRequired("source")
	createCmd.MarkFlagRequired("output")
}

func splitCSV(s string) []string {
	if s == "" {
		return []string{}
	}
	parts := strings.Split(s, ",")
	result := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			result = append(result, p)
		}
	}
	return result
}
