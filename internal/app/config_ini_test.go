package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

func TestConfigINIRoundTripsEveryOption(t *testing.T) {
	s := ui.DefaultClientSettings()
	if platform.RendererConfigurable {
		s.Renderer = platform.RendererDX11
	}
	s.DisplayMode.Width, s.DisplayMode.Height = 1360, 768
	s.Music, s.Effects, s.Ambient = .25, .5, 0
	s.Details, s.VisualDistance, s.Glow = 0, 1, 2
	s.HideCloak, s.SwapMouse, s.BannedWords, s.VSync = true, true, true, false
	s.FPSCap = true
	s.ChatRows = [2]int{13, 10}
	s.Spare[3] = true
	s.Bindings[4] = 65
	raw := encodeConfigINI(s)
	for _, want := range []string{"[VIDEO]\r\nSIZE_X=1360", "TEXTURE=LOW", "RANGE=MIDDLE", "CLOAK=FALSE", "VOL_BGM=25", "INV_MOUSE=TRUE", "FPS_LIMIT=120", "[KEYS]"} {
		if !strings.Contains(string(raw), want) {
			t.Fatalf("missing %q in\n%s", want, raw)
		}
	}
	if hasRenderer := strings.Contains(string(raw), "RENDERER=DX11"); hasRenderer != platform.RendererConfigurable {
		t.Fatalf("renderer presence in saved CONFIG.INI = %t", hasRenderer)
	}
	got, err := decodeConfigINI(raw)
	if err != nil || got != s {
		t.Fatalf("round trip changed settings: %v\n%+v\n%+v", err, got, s)
	}
}

func TestConfigINIMigratesSettingsJSON(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("APPDATA", dir)
	t.Setenv("GX_CONFIG_DIR", dir)
	legacy, _ := settingsPath()
	os.MkdirAll(filepath.Dir(legacy), 0700)
	os.WriteFile(legacy, []byte(`{"Music":0.5,"HideHelmet":true}`), 0600)
	a := inputApp()
	a.cfg.RememberLayout = true
	a.loadClientSettings()
	raw, err := os.ReadFile(filepath.Join(dir, "CONFIG.INI"))
	if err != nil || !strings.Contains(string(raw), "VOL_BGM=50") || !strings.Contains(string(raw), "HELMET=FALSE") {
		t.Fatalf("settings.json not migrated: %v\n%s", err, raw)
	}
}

func TestConfigINIIsCreatedWithDefaults(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("APPDATA", dir)
	t.Setenv("GX_CONFIG_DIR", dir)
	a := inputApp()
	a.cfg.RememberLayout = true
	a.loadClientSettings()
	raw, err := os.ReadFile(filepath.Join(dir, "CONFIG.INI"))
	if err != nil {
		t.Fatal("CONFIG.INI was not created:", err)
	}
	got, err := decodeConfigINI(raw)
	if err != nil || got != a.clientSettings() {
		t.Fatalf("written defaults do not load back: %v", err)
	}
}

func TestConfigINIIgnoresLegacyGraphicsAPI(t *testing.T) {
	settings, err := decodeConfigINI([]byte("[GX]\nAPI=4\nGRAPHICS_API=D3D12\nVSYNC=FALSE\n"))
	if err != nil || settings.VSync {
		t.Fatalf("legacy API option blocked loading settings: %v", err)
	}
	if encoded := string(encodeConfigINI(settings)); strings.Contains(encoded, "\r\nAPI=") || strings.Contains(encoded, "\r\nGRAPHICS_API=") {
		t.Fatal("saving settings kept the retired API selector")
	}
}

func TestStartupRendererReadsOnlyGraphicsPreference(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("GX_CONFIG_DIR", dir)
	fallback := platform.RendererVulkan
	if platform.RendererConfigurable {
		fallback = platform.RendererAuto
	}
	if renderer, err := StartupRenderer(); renderer != fallback || err != nil {
		t.Fatalf("missing CONFIG.INI: renderer=%v error=%v", renderer, err)
	}
	dx11 := fallback
	if platform.RendererConfigurable {
		dx11 = platform.RendererDX11
	}
	for _, tc := range []struct {
		ini  string
		want platform.RendererPreference
	}{{"dx11", dx11}, {"opengl", fallback}} {
		raw := []byte("[VIDEO]\nSIZE_X=invalid\n[gx]\nrenderer=" + tc.ini + "\n")
		if err := os.WriteFile(filepath.Join(dir, "CONFIG.INI"), raw, 0600); err != nil {
			t.Fatal(err)
		}
		if renderer, err := StartupRenderer(); renderer != tc.want || err != nil {
			t.Fatalf("saved renderer=%q got %v, error=%v; want %v", tc.ini, renderer, err, tc.want)
		}
	}
}
