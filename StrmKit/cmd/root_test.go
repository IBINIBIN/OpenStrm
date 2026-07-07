package cmd

import (
	"testing"
)

func TestRootCmd_DbFlag(t *testing.T) {
	// Verify --db flag is registered with correct default
	flag := rootCmd.PersistentFlags().Lookup("db")
	if flag == nil {
		t.Fatal("--db flag not registered")
	}
	if flag.DefValue != "./strmkit.db" {
		t.Errorf("default: got %q, want ./strmkit.db", flag.DefValue)
	}
}

func TestRootCmd_RunHelp(t *testing.T) {
	// Verify Execute does not panic
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("Execute panicked: %v", r)
		}
	}()

	rootCmd.SetArgs([]string{"--help"})
	_ = rootCmd.Execute()
}
