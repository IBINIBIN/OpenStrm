package cmd

import (
	"fmt"
	"strconv"
	"time"

	"github.com/spf13/cobra"
)

var runForce bool

var runCmd = &cobra.Command{
	Use:   "run <id>",
	Short: "Run a task",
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

		// 处理 --force：临时启用任务
		wasDisabled := false
		if !task.Enabled {
			if !runForce {
				return fmt.Errorf("task %q is disabled, use --force to run anyway", task.Name)
			}
			wasDisabled = true
			task.Enabled = true
			if err := eng.TaskStore().Update(task); err != nil {
				return fmt.Errorf("enable task: %w", err)
			}
		}

		fmt.Fprintf(cmd.OutOrStdout(), "Task %q started...\n", task.Name)
		start := time.Now()

		runErr := eng.Run(id)

		elapsed := time.Since(start)

		// 使用 defer 确保 disabled 状态恢复（即使 Run panic）
		if wasDisabled {
			defer func() {
				task.Enabled = false
				if err := eng.TaskStore().Update(task); err != nil {
					panic(fmt.Errorf("restore disabled state: %w", err))
				}
			}()
		}

		// 获取最新日志
		logs, logErr := eng.Logger().GetLogs(id, 1)
		if logErr != nil || len(logs) == 0 {
			if runErr != nil {
				return runErr
			}
			return logErr
		}
		lastLog := logs[0]

		fmt.Fprintf(cmd.OutOrStdout(), "New:      %d .strm generated\n", lastLog.NewFiles)
		fmt.Fprintf(cmd.OutOrStdout(), "Deleted:  %d orphaned\n", lastLog.DeletedFiles)
		fmt.Fprintf(cmd.OutOrStdout(), "Status:   %s\n", lastLog.Status)
		fmt.Fprintf(cmd.OutOrStdout(), "Duration: %.1fs\n", elapsed.Seconds())

		if lastLog.ErrorMsg != "" {
			fmt.Fprintf(cmd.OutOrStdout(), "Errors:   %s\n", lastLog.ErrorMsg)
		}

		return runErr
	},
}

func init() {
	rootCmd.AddCommand(runCmd)
	runCmd.Flags().BoolVarP(&runForce, "force", "f", false, "run even if task is disabled")
}
