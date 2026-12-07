package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoader_Load(t *testing.T) {
	tests := []struct {
		name    string
		files   map[string]string
		want    int
		wantErr string
	}{
		{
			name: "multiple config files",
			files: map[string]string{
				"router1.config": `
device: R1
interface: eth0 10.0.1.1/24
`,
				"router2.config": `
device: R2
interface: eth0 10.0.2.1/24
`,
			},
			want: 2,
		},
		{
			name:  "empty directory",
			files: map[string]string{},
			want:  0,
		},
		{
			name: "invalid config",
			files: map[string]string{
				"router1.config": `
device: R1
interface: eth0 invalid
`,
			},
			wantErr: "parse config file",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()

			for name, content := range tt.files {
				path := filepath.Join(dir, name)

				if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
					t.Fatalf("write config file: %v", err)
				}
			}

			loader := NewLoader(dir)

			got, err := loader.Load()

			if tt.wantErr != "" {
				if err == nil {
					t.Fatal("expected error, got nil")
				}

				if !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("expected error containing %q, got %q", tt.wantErr, err)
				}

				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if len(got) != tt.want {
				t.Fatalf("expected %d devices, got %d", tt.want, len(got))
			}
		})
	}
}

func TestLoader_LoadNonexistentDirectory(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "missing")

	loader := NewLoader(dir)

	_, err := loader.Load()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestLoader_LoadSkipsDirectories(t *testing.T) {
	dir := t.TempDir()

	config := `
device: R1
interface: eth0 10.0.1.1/24
`

	if err := os.WriteFile(
		filepath.Join(dir, "router.config"),
		[]byte(config),
		0o600,
	); err != nil {
		t.Fatalf("write config file: %v", err)
	}

	if err := os.Mkdir(filepath.Join(dir, "nested"), 0o700); err != nil {
		t.Fatalf("create nested directory: %v", err)
	}

	loader := NewLoader(dir)

	got, err := loader.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(got) != 1 {
		t.Fatalf("expected 1 device, got %d", len(got))
	}

	if got[0].Name != "R1" {
		t.Errorf("expected device R1, got %q", got[0].Name)
	}
}

func TestLoader_LoadFixture(t *testing.T) {
	configDir := filepath.Join("..", "..", "fixture", "config")
	loader := NewLoader(configDir)

	got, err := loader.Load()
	if err != nil {
		t.Fatalf("load fixture: %v", err)
	}

	if len(got) == 0 {
		t.Fatal("expected at least one device in fixture")
	}

	t.Logf("loaded %d devices from fixture", len(got))

	for _, device := range got {
		t.Logf(
			"device: %s, interfaces: %d, routes: %d, ACL rules: %d",
			device.Name,
			len(device.Interfaces),
			len(device.Routes),
			len(device.ACL),
		)
	}
}
