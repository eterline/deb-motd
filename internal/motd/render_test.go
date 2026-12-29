package motd

import (
	"bytes"
	"strings"
	"testing"

	"github.com/eterline/deb-motd/internal/config"
)

func TestRenderPlainText(t *testing.T) {
	var b bytes.Buffer
	cfg := config.InitDebMotdConfig()
	Render(cfg, &b, Info{Hostname: "node-1", OS: "Debian GNU/Linux", Kernel: "6.1", Architecture: "amd64", Uptime: "2d 3h", InitSystem: "systemd", Temperature: "N/A", Date: "now", Version: "test"}, RenderOptions{})
	got := b.String()
	for _, want := range []string{"DEB-MOTD", "node-1", "Debian GNU/Linux", "systemd", "Collection time:"} {
		if !strings.Contains(got, want) {
			t.Errorf("output does not contain %q", want)
		}
	}
	if strings.Contains(got, "\x1b[") {
		t.Fatal("plain-text output contains ANSI escape codes")
	}
}

func TestPercent(t *testing.T) {
	if got := percent(50, 200); got != 25 {
		t.Fatalf("percent = %d, want 25", got)
	}
	if got := percent(1, 0); got != 0 {
		t.Fatalf("zero denominator = %d, want 0", got)
	}
}

func TestCountLines(t *testing.T) {
	if got := countLines("Listing...\npkg/a stable 1\npkg/b stable 2", "Listing..."); got != 2 {
		t.Fatalf("countLines = %d, want 2", got)
	}
}
