package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/Spelunkern/Shaiya-GX/internal/data/ini"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

// CONFIG.INI sits in the client folder, beside the data folder and normally
// the executable, as in the original client.
// Options with an original key keep its section and name ([VIDEO], [SOUND],
// [USER], [INTERFACE]); GX-only options live in [GX] and key bindings in
// [KEYS]. GX_CONFIG_DIR overrides the folder (tests, portable layouts).
const configININame = "CONFIG.INI"

var clientFolder string

// SetClientFolder names the folder holding the data folder; CONFIG.INI is
// written there. Without it the executable's folder is used.
func SetClientFolder(dir string) { clientFolder = dir }

func configINIPath() (string, error) {
	if dir := os.Getenv("GX_CONFIG_DIR"); dir != "" {
		return filepath.Join(dir, configININame), nil
	}
	if clientFolder != "" {
		return filepath.Join(clientFolder, configININame), nil
	}
	dir, err := ExecutableClientFolder()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, configININame), nil
}

// ExecutableClientFolder locates portable data and configuration.
func ExecutableClientFolder() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	return filepath.Dir(exe), nil
}

// StartupRenderer reads only the renderer choice so unrelated settings cannot
// prevent the configured graphics backend from booting.
func StartupRenderer() (platform.RendererPreference, error) {
	if !platform.RendererConfigurable {
		return platform.RendererVulkan, nil
	}
	path, err := configINIPath()
	if err != nil {
		return platform.RendererAuto, err
	}
	raw, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return platform.RendererAuto, nil
	}
	if err != nil {
		return platform.RendererAuto, err
	}
	for _, section := range ini.Parse(raw) {
		if strings.EqualFold(section.Name, "GX") {
			if value, ok := section.Get("RENDERER"); ok {
				if renderer, valid := parseRendererINI(value); valid {
					return renderer, nil
				}
				return platform.RendererAuto, fmt.Errorf("%s: invalid GX/RENDERER %q", configININame, value)
			}
		}
	}
	return platform.RendererAuto, nil
}

func parseRendererINI(value string) (platform.RendererPreference, bool) {
	if strings.EqualFold(strings.TrimSpace(value), "OPENGL") {
		return platform.RendererAuto, true
	}
	return platform.ParseRenderer(value)
}

var levelNames = [3]string{"LOW", "MIDDLE", "HIGH"}

func boolINI(v bool) string {
	if v {
		return "TRUE"
	}
	return "FALSE"
}

type iniField struct {
	section, key string
	get          func(*ui.ClientSettings) string
	set          func(*ui.ClientSettings, string) error
}

func boolField(section, key string, p func(*ui.ClientSettings) *bool, invert bool) iniField {
	return iniField{section, key,
		func(s *ui.ClientSettings) string { return boolINI(*p(s) != invert) },
		func(s *ui.ClientSettings, v string) error {
			switch strings.ToUpper(v) {
			case "TRUE", "1":
				*p(s) = !invert
			case "FALSE", "0":
				*p(s) = invert
			default:
				return fmt.Errorf("%s/%s: %q is not TRUE or FALSE", section, key, v)
			}
			return nil
		}}
}

func intField(section, key string, p func(*ui.ClientSettings) *int) iniField {
	return iniField{section, key,
		func(s *ui.ClientSettings) string { return strconv.Itoa(*p(s)) },
		func(s *ui.ClientSettings, v string) (err error) { *p(s), err = strconv.Atoi(v); return }}
}

func levelField(section, key string, p func(*ui.ClientSettings) *int) iniField {
	return iniField{section, key,
		func(s *ui.ClientSettings) string {
			if l := *p(s); l >= 0 && l < len(levelNames) {
				return levelNames[l]
			}
			return strconv.Itoa(*p(s))
		},
		func(s *ui.ClientSettings, v string) error {
			for i, name := range levelNames {
				if strings.EqualFold(v, name) {
					*p(s) = i
					return nil
				}
			}
			n, err := strconv.Atoi(v)
			*p(s) = n
			return err
		}}
}

func volumeField(section, key string, p func(*ui.ClientSettings) *float64) iniField {
	return iniField{section, key,
		func(s *ui.ClientSettings) string { return strconv.FormatFloat(*p(s)*100, 'f', -1, 64) },
		func(s *ui.ClientSettings, v string) error {
			n, err := strconv.ParseFloat(v, 64)
			*p(s) = n / 100
			return err
		}}
}

var configFields = func() []iniField {
	f := []iniField{
		intField("VIDEO", "SIZE_X", func(s *ui.ClientSettings) *int { return &s.DisplayMode.Width }),
		intField("VIDEO", "SIZE_Y", func(s *ui.ClientSettings) *int { return &s.DisplayMode.Height }),
		{"VIDEO", "DISPLAY_KIND",
			func(s *ui.ClientSettings) string { return strconv.Itoa(int(s.DisplayMode.Kind)) },
			func(s *ui.ClientSettings, v string) error {
				n, err := strconv.ParseUint(v, 10, 8)
				s.DisplayMode.Kind = platform.DisplayKind(n)
				return err
			}},
		intField("VIDEO", "SCREEN_MODE", func(s *ui.ClientSettings) *int { return (*int)(&s.ScreenMode) }),
		levelField("VIDEO", "TEXTURE", func(s *ui.ClientSettings) *int { return &s.Details }),
		levelField("VIDEO", "RANGE", func(s *ui.ClientSettings) *int { return &s.VisualDistance }),
		intField("VIDEO", "GLOW_LEVEL", func(s *ui.ClientSettings) *int { return &s.Glow }),
		intField("VIDEO", "GAMMA", func(s *ui.ClientSettings) *int { return &s.Brightness }),
		boolField("VIDEO", "SHADOW", func(s *ui.ClientSettings) *bool { return &s.Shadows }, false),
		boolField("VIDEO", "WATER", func(s *ui.ClientSettings) *bool { return &s.Water }, false),
		boolField("VIDEO", "CLOAK", func(s *ui.ClientSettings) *bool { return &s.HideCloak }, true),
		boolField("VIDEO", "HELMET", func(s *ui.ClientSettings) *bool { return &s.HideHelmet }, true),
		boolField("VIDEO", "WEAPONEFF", func(s *ui.ClientSettings) *bool { return &s.SkillEffects }, false),

		volumeField("SOUND", "VOL_BGM", func(s *ui.ClientSettings) *float64 { return &s.Music }),
		volumeField("SOUND", "VOL_EFFECT", func(s *ui.ClientSettings) *float64 { return &s.Effects }),
		volumeField("SOUND", "VOL_WORLD", func(s *ui.ClientSettings) *float64 { return &s.Ambient }),
		boolField("SOUND", "VOICE_CHAR", func(s *ui.ClientSettings) *bool { return &s.CharacterSound }, false),
		boolField("SOUND", "DANGER_DETECT", func(s *ui.ClientSettings) *bool { return &s.RiskSensor }, false),

		boolField("USER", "USE_MOUSE", func(s *ui.ClientSettings) *bool { return &s.UseMouse }, false),
		boolField("USER", "INV_MOUSE", func(s *ui.ClientSettings) *bool { return &s.SwapMouse }, false),
		boolField("USER", "INV_MOUSE_UPDOWN", func(s *ui.ClientSettings) *bool { return &s.InvertY }, false),
		intField("USER", "MOUSE_SENSITIVITY", func(s *ui.ClientSettings) *int { return &s.MouseSensitivity }),
		boolField("USER", "MY_NAME", func(s *ui.ClientSettings) *bool { return &s.OwnName }, false),
		boolField("USER", "USER_NAME", func(s *ui.ClientSettings) *bool { return &s.PlayerNames }, false),
		boolField("USER", "MONSTER_NAME", func(s *ui.ClientSettings) *bool { return &s.MonsterNames }, false),
		boolField("USER", "USE_FILTER", func(s *ui.ClientSettings) *bool { return &s.BannedWords }, false),
		boolField("USER", "REJECT_FIGHT", func(s *ui.ClientSettings) *bool { return &s.RejectBattle }, false),
		boolField("USER", "REJECT_PARTY", func(s *ui.ClientSettings) *bool { return &s.RejectParty }, false),
		boolField("USER", "REJECT_TRADE", func(s *ui.ClientSettings) *bool { return &s.RejectTrade }, false),
		boolField("USER", "WARNING_MSG", func(s *ui.ClientSettings) *bool { return &s.WarningMsg }, false),
		boolField("USER", "SCREEN_SWING", func(s *ui.ClientSettings) *bool { return &s.ShakeScreen }, false),
		boolField("USER", "TALK_BALLOON", func(s *ui.ClientSettings) *bool { return &s.WordBalloon }, false),
		boolField("USER", "HIDE_DAMAGE", func(s *ui.ClientSettings) *bool { return &s.HideDamage }, false),

		intField("INTERFACE", "CHAT_ROWS_1", func(s *ui.ClientSettings) *int { return &s.ChatRows[0] }),
		intField("INTERFACE", "CHAT_ROWS_2", func(s *ui.ClientSettings) *int { return &s.ChatRows[1] }),
		{"INTERFACE", "CHAT_FILTERS",
			func(s *ui.ClientSettings) string { return strconv.Itoa(int(s.ChatFilters)) },
			func(s *ui.ClientSettings, v string) error {
				n, err := strconv.ParseUint(v, 10, 8)
				s.ChatFilters = uint8(n)
				return err
			}},
		boolField("INTERFACE", "CHAT_TRANSPARENT", func(s *ui.ClientSettings) *bool { return &s.ChatTransparent }, false),

		boolField("GX", "ANTI_ALIASING", func(s *ui.ClientSettings) *bool { return &s.AntiAliasing }, false),
		boolField("GX", "OTHER_SHADOWS", func(s *ui.ClientSettings) *bool { return &s.OtherShadows }, false),
		boolField("GX", "MOB_EFFECTS", func(s *ui.ClientSettings) *bool { return &s.MobEffects }, false),
		boolField("GX", "VSYNC", func(s *ui.ClientSettings) *bool { return &s.VSync }, false),
		// 0 or 120; any older nonzero limit reads as the cap.
		{"GX", "FPS_LIMIT",
			func(s *ui.ClientSettings) string {
				if s.FPSCap {
					return strconv.Itoa(ui.FPSCapLimit)
				}
				return "0"
			},
			func(s *ui.ClientSettings, v string) error {
				n, err := strconv.Atoi(v)
				s.FPSCap = n > 0
				return err
			}},
		boolField("GX", "ENCHANT_EFFECTS", func(s *ui.ClientSettings) *bool { return &s.EnchantEffects }, false),
		boolField("GX", "OTHER_CLOAK", func(s *ui.ClientSettings) *bool { return &s.HideOtherCloak }, true),
		boolField("GX", "OTHER_HELMET", func(s *ui.ClientSettings) *bool { return &s.HideOtherHelmet }, true),
		boolField("GX", "OTHER_SKILL_EFFECTS", func(s *ui.ClientSettings) *bool { return &s.OtherSkillEffects }, false),
		boolField("GX", "OTHER_ENCHANT_EFFECTS", func(s *ui.ClientSettings) *bool { return &s.OtherEnchantEffects }, false),
		boolField("GX", "MAP_EFFECTS", func(s *ui.ClientSettings) *bool { return &s.MapEffects }, false),
		{"GX", "SPARE",
			func(s *ui.ClientSettings) string {
				var bits uint32
				for i, on := range s.Spare {
					if on {
						bits |= 1 << i
					}
				}
				return strconv.FormatUint(uint64(bits), 10)
			},
			func(s *ui.ClientSettings, v string) error {
				bits, err := strconv.ParseUint(v, 10, 32)
				for i := range s.Spare {
					s.Spare[i] = bits&(1<<i) != 0
				}
				return err
			}},
	}
	if platform.RendererConfigurable {
		f = append(f, iniField{"GX", "RENDERER",
			func(s *ui.ClientSettings) string { return s.Renderer.String() },
			func(s *ui.ClientSettings, v string) error { s.Renderer, _ = parseRendererINI(v); return nil }})
	}
	for i := range len(platform.KeyBindings{}) {
		f = append(f, iniField{"KEYS", fmt.Sprintf("KEY_%02d", i),
			func(s *ui.ClientSettings) string { return strconv.Itoa(int(s.Bindings[i])) },
			func(s *ui.ClientSettings, v string) error {
				n, err := strconv.Atoi(v)
				s.Bindings[i] = platform.PhysicalKey(n)
				return err
			}})
	}
	return f
}()

// encodeConfigINI writes the settings in section order, CRLF like the
// original file.
func encodeConfigINI(s ui.ClientSettings) []byte {
	var b strings.Builder
	section := ""
	for _, f := range configFields {
		if f.section != section {
			if section != "" {
				b.WriteString("\r\n")
			}
			section = f.section
			b.WriteString("[" + section + "]\r\n")
		}
		b.WriteString(f.key + "=" + f.get(&s) + "\r\n")
	}
	return []byte(b.String())
}

// decodeConfigINI starts from the defaults; missing keys keep them and
// unknown keys are ignored.
func decodeConfigINI(raw []byte) (ui.ClientSettings, error) {
	s := ui.DefaultClientSettings()
	sections := ini.Parse(raw)
	for _, f := range configFields {
		for _, sec := range sections {
			if !strings.EqualFold(sec.Name, f.section) {
				continue
			}
			if v, ok := sec.Get(f.key); ok {
				if err := f.set(&s, v); err != nil {
					return s, fmt.Errorf("%s: %w", configININame, err)
				}
			}
			break
		}
	}
	return s, nil
}
