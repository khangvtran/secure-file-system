package api

import (
	"path/filepath"
	"testing"
)

func TestResolveSafeDir(t *testing.T) {
	baseDir := "/Users/JohnSmith/teleport/int-fs-johnsmith"

	tests := []struct {
		name        string
		requested   string
		want        string
		expectError bool
	}{
		{
			name:        "normal path",
			requested:   "web/src",
			want:        filepath.Join(baseDir, "web/src"),
			expectError: false,
		},
		{
			name:        "dot segments normalize correctly",
			requested:   "././web/../web/src",
			want:        filepath.Join(baseDir, "web/src"),
			expectError: false,
		},
		{
			name:        "traversal collapses into project etc",
			requested:   "../../../../etc",
			want:        filepath.Join(baseDir, "etc"),
			expectError: false,
		},
		{
			name:        "mixed path collapses into project cert-key",
			requested:   "web/../../cert-key",
			want:        filepath.Join(baseDir, "cert-key"),
			expectError: false,
		},
		{
			name:        "empty path resolves to base dir",
			requested:   "",
			want:        baseDir,
			expectError: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := resolveSafeDir(baseDir, tc.requested)

			if tc.expectError {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}
