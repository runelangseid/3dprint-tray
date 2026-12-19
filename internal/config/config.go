package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	settingsName     = "settings.ini"
	AppDirName       = "3dprint-tray"
	legacyAppDirName = "Heat Button"
)

type Config struct {
	Username       string
	Password       string
	IP             string
	Title          string
	Nozzle         int
	Bed            int
	TimerMinutes   int
	Storage        string
	Model          string
	NozzleDiameter string
	PushoverUser   string
	PushoverToken  string
	HAURL          string
	HAToken        string
	HASwitch       string
}

func Find() (string, error) {
	exeDir := ""
	if exe, err := os.Executable(); err == nil {
		exeDir = filepath.Dir(exe)
	}
	cwd := ""
	if wd, err := os.Getwd(); err == nil {
		cwd = wd
	}
	userDir := ""
	legacyUserDir := ""
	if dir, err := os.UserConfigDir(); err == nil {
		userDir = filepath.Join(dir, AppDirName)
		legacyUserDir = filepath.Join(dir, legacyAppDirName)
	}
	return findIn(exeDir, userDir, legacyUserDir, cwd)
}

func findIn(exeDir, userDir, legacyUserDir, cwd string) (string, error) {
	search := settingsCandidates(exeDir, userDir, legacyUserDir, cwd)
	for _, path := range search {
		if st, err := os.Stat(path); err == nil && !st.IsDir() {
			return path, nil
		}
	}
	create := settingsCandidates(exeDir, userDir, cwd)
	if len(create) == 0 {
		return "", fmt.Errorf("fant ikke %s", settingsName)
	}
	var lastErr error
	for _, dest := range create {
		if err := os.MkdirAll(filepath.Dir(dest), 0700); err != nil {
			lastErr = err
			continue
		}
		if err := os.WriteFile(dest, []byte(Template()), 0600); err != nil {
			lastErr = err
			continue
		}
		return "", fmt.Errorf("laget %s. Fyll inn passord fra printeren og start programmet på nytt.", dest)
	}
	return "", fmt.Errorf("fant ikke %s, og klarte ikke å lage den: %v", settingsName, lastErr)
}

func settingsCandidates(dirs ...string) []string {
	var candidates []string
	for _, dir := range dirs {
		if dir == "" {
			continue
		}
		path := filepath.Join(dir, settingsName)
		seen := false
		for _, existing := range candidates {
			if samePath(existing, path) {
				seen = true
				break
			}
		}
		if !seen {
			candidates = append(candidates, path)
		}
	}
	return candidates
}

func Load(path string) (Config, error) {
	var cfg Config
	raw, err := os.ReadFile(path)
	if err != nil {
		return cfg, fmt.Errorf("kan ikke lese %s: %v", path, err)
	}
	text := strings.TrimPrefix(string(raw), "\uFEFF")
	values := map[string]string{}
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		eq := strings.IndexByte(line, '=')
		if eq < 0 {
			return cfg, fmt.Errorf("uforståelig linje i %s: %s", path, line)
		}
		key := strings.ToLower(strings.TrimSpace(line[:eq]))
		val := strings.TrimSpace(line[eq+1:])
		if i := strings.Index(val, " #"); i >= 0 {
			val = strings.TrimSpace(val[:i])
		}
		values[key] = strings.Trim(val, `"'`)
	}

	cfg.Username = values["username"]
	cfg.Password = values["password"]
	cfg.IP = strings.TrimPrefix(strings.TrimPrefix(values["ip"], "http://"), "https://")
	cfg.IP = strings.TrimRight(cfg.IP, "/")
	cfg.Title = values["title"]
	cfg.Storage = strings.Trim(values["storage"], "/")
	cfg.Model = values["model"]
	cfg.NozzleDiameter = values["nozzle_diameter"]

	if cfg.Username == "" || cfg.IP == "" || cfg.Title == "" {
		return cfg, fmt.Errorf("settings.ini må ha username, ip og title")
	}
	if cfg.Password == "" {
		return cfg, fmt.Errorf("passord mangler i %s. Det står på printeren under Innstillinger, Nettverk, PrusaLink.", path)
	}
	if cfg.Storage == "" {
		cfg.Storage = "usb"
	}

	if cfg.Nozzle, err = requiredInt(values, "nozzle", 1, 300); err != nil {
		return cfg, err
	}
	if cfg.Bed, err = requiredInt(values, "bed", 1, 120); err != nil {
		return cfg, err
	}
	if cfg.TimerMinutes, err = requiredInt(values, "timer_minutes", 0, 240); err != nil {
		return cfg, err
	}
	cfg.PushoverUser = values["pushover_user"]
	cfg.PushoverToken = values["pushover_token"]
	if (cfg.PushoverUser == "") != (cfg.PushoverToken == "") {
		return cfg, fmt.Errorf("pushover_user og pushover_token må fylles ut sammen, eller stå tomme")
	}
	cfg.HAURL = strings.TrimRight(values["ha_url"], "/")
	cfg.HAToken = values["ha_token"]
	cfg.HASwitch = strings.ToLower(values["ha_switch"])
	haSet := 0
	if cfg.HAURL != "" {
		haSet++
	}
	if cfg.HAToken != "" {
		haSet++
	}
	if cfg.HASwitch != "" {
		haSet++
	}
	if haSet != 0 && haSet != 3 {
		return cfg, fmt.Errorf("ha_url, ha_token og ha_switch må fylles ut sammen, eller stå tomme")
	}
	if cfg.HAURL != "" {
		if !strings.Contains(cfg.HAURL, "://") {
			cfg.HAURL = "http://" + cfg.HAURL
		}
		if !strings.HasPrefix(cfg.HAURL, "http://") && !strings.HasPrefix(cfg.HAURL, "https://") {
			return cfg, fmt.Errorf("ha_url må starte med http:// eller https://")
		}
		if !strings.Contains(cfg.HASwitch, ".") || strings.ContainsAny(cfg.HASwitch, " /") {
			return cfg, fmt.Errorf("ha_switch må være en entity-id, for eksempel switch.printer")
		}
	}
	return cfg, nil
}

func (c Config) PushoverEnabled() bool {
	return c.PushoverUser != "" && c.PushoverToken != ""
}

func (c Config) HAEnabled() bool {
	return c.HAURL != "" && c.HAToken != "" && c.HASwitch != ""
}

func Template() string {
	return `# PrusaLink. Brukernavn er vanligvis maker.
# Passordet står på printeren: Innstillinger → Nettverk → PrusaLink.
username = maker
password =
ip = 192.168.1.34
title = MK4S

# Preheat PETG på MK4S: dyse 170 °C, seng 85 °C.
# 170 er temperaturen menyen Preheat faktisk varmer dysen til.
# Full printetemperatur for PETG er 230 °C. Bytt nozzle under hvis du vil det.
nozzle = 170
bed = 85

# Minutter før printeren skrur av varmen av seg selv. 0 hopper over kommandoen.
timer_minutes = 30

# Lagring på printeren. En USB-pinne må sitte i skriveren.
storage = usb

# Må stemme med printeren, ellers ber skjermen om bekreftelse.
model = MK4S
nozzle_diameter = 0.4

# Pushover. Tomme felt skrur av varselet.
# Brukernøkkelen står på https://pushover.net/
# App-nøkkelen lages under Your Applications.
pushover_user =
pushover_token =

# Home Assistant. Tomme felt skjuler av og på for strømmen.
# Nøkkelen lages i profilen: Sikkerhet, Langlevde tilgangsnøkler.
# ha_switch er entity-id for strømbryteren, for eksempel switch.printer.
ha_url =
ha_token =
ha_switch =
`
}

func samePath(a, b string) bool {
	aa, err1 := filepath.Abs(a)
	bb, err2 := filepath.Abs(b)
	if err1 != nil || err2 != nil {
		return strings.EqualFold(a, b)
	}
	return strings.EqualFold(aa, bb)
}

func requiredInt(values map[string]string, key string, min, max int) (int, error) {
	raw, ok := values[key]
	if !ok || raw == "" {
		return 0, fmt.Errorf("settings.ini mangler %s", key)
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("%s må være et heltall", key)
	}
	if n < min || n > max {
		return 0, fmt.Errorf("%s må være mellom %d og %d", key, min, max)
	}
	return n, nil
}
