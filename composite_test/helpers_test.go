package composite_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/elusiv0/netopia/internal/app"
	"github.com/elusiv0/netopia/internal/cli"
	"github.com/elusiv0/netopia/internal/config"
	"github.com/elusiv0/netopia/internal/engine"
)

func runFixture(t *testing.T, name string) (string, error) {
	t.Helper()

	fixtureDir := filepath.Join("fixtures", name)

	input, err := os.ReadFile(filepath.Join(fixtureDir, "in"))
	if err != nil {
		t.Fatalf("read fixture input: %v", err)
	}

	loader := config.NewLoader(filepath.Join(fixtureDir, "config"))
	networkEngine, err := engine.NewEngine(loader)
	if err != nil {
		t.Fatalf("create engine: %v", err)
	}

	application := app.New(networkEngine)

	rootCmd, err := cli.NewRootCommand(application)
	if err != nil {
		t.Fatalf("create root command: %v", err)
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	rootCmd.SetOut(&stdout)
	rootCmd.SetErr(&stderr)
	rootCmd.SetArgs(strings.Fields(string(input)))

	err = rootCmd.Execute()

	if stderr.Len() > 0 {
		t.Errorf("unexpected stderr: %s", stderr.String())
	}

	return stdout.String(), err
}

func assertFixtureOutput(t *testing.T, name string) {
	t.Helper()

	fixtureDir := filepath.Join("fixtures", name)

	expected, err := os.ReadFile(filepath.Join(fixtureDir, "out"))
	if err != nil {
		t.Fatalf("read fixture output: %v", err)
	}

	got, err := runFixture(t, name)
	if err != nil {
		t.Fatalf("execute CLI: %v", err)
	}

	got = strings.TrimSpace(strings.ReplaceAll(got, "\r\n", "\n"))
	expectedOutput := strings.TrimSpace(strings.ReplaceAll(string(expected), "\r\n", "\n"))

	if got != expectedOutput {
		t.Errorf(
			"unexpected CLI output\n got: %q\nwant: %q",
			got,
			expectedOutput,
		)
	}
}
