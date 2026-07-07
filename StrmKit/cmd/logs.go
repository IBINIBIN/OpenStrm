package cmd

import (
	"fmt"
	"strconv"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"
)

var logsLimit int

var logsCmd = &cobra.Command{
	Use:   "logs <id>",
	Short: "Show task execution logs",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid task id: %s", args[0])
		}

		// 验证任务存在
		_, err = eng.TaskStore().Get(id)
		if err != nil {
			return fmt.Errorf("task %d not found", id)
		}

		logs, err := eng.Logger().GetLogs(id, logsLimit)
		if err != nil {
			return fmt.Errorf("get logs: %w", err)
		}

		w := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "ID\tSTATUS\tNEW\tDEL\tSTARTED\tDURATION\tERROR")

		for _, lg := range logs {
			duration := ""
			if lg.FinishedAt != nil {
				duration = lg.FinishedAt.Sub(lg.StartedAt).Truncate(time.Millisecond * 100).String()
			}
			fmt.Fprintf(w, "%d\t%s\t%d\t%d\t%s\t%s\t%s\n",
				lg.ID, lg.Status, lg.NewFiles, lg.DeletedFiles,
				lg.StartedAt.Format("2006-01-02 15:04"),
				duration, lg.ErrorMsg,
			)
		}

		return w.Flush()
	},
}

func init() {
	rootCmd.AddCommand(logsCmd)
	logsCmd.Flags().IntVarP(&logsLimit, "limit", "n", 10, "number of log entries to show")
}
