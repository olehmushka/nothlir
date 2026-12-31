package settings_test

import (
	"testing"

	"github.com/olehmushka/nothlir/server/internal/platform/settings"
)

// There is no sign-in yet, so the default must only be open to this computer.
func TestAddress(t *testing.T) {
	tests := []struct{ name, value, want string }{
		{"default", "", "127.0.0.1:8080"},
		{"changed", "127.0.0.1:9000", "127.0.0.1:9000"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("NOTHLIR_ADDRESS", tt.value)
			if got := settings.FromEnvironment().Address; got != tt.want {
				t.Errorf("address = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestWebDir(t *testing.T) {
	for _, want := range []string{"", "/srv/web"} {
		t.Setenv("NOTHLIR_WEB_DIR", want)
		if got := settings.FromEnvironment().WebDir; got != want {
			t.Errorf("folder = %q, want %q", got, want)
		}
	}
}
