package cmd

import (
	"fmt"
	"os"

	"strmkit/engine"

	"github.com/spf13/cobra"
)

var (
	dbPath string
	eng    *engine.Engine
)

var rootCmd = &cobra.Command{
	Use:   "strmkit",
	Short: "OpenStrm - media STRM file generator",
	Long:  "OpenStrm generates .strm files from local media directories for Emby/Jellyfin/Plex.",
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		var err error
		eng, err = engine.New(dbPath)
		if err != nil {
			return fmt.Errorf("open database: %w", err)
		}
		return nil
	},
	PersistentPostRunE: func(cmd *cobra.Command, args []string) error {
		if eng != nil {
			return eng.Close()
		}
		return nil
	},
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&dbPath, "db", "d", "./strmkit.db", "database file path")
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
