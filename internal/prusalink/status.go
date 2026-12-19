package prusalink

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"3dprint-tray/internal/config"
)

func NewClient() *http.Client {
	return &http.Client{
		Timeout: 30 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}

type Snapshot struct {
	Online         bool
	Err            string
	State          string
	TempNozzle     float64
	TargetNozzle   float64
	TempBed        float64
	TargetBed      float64
	HasTemps       bool
	Progress       float64
	HasProgress    bool
	TimeRemaining  int
	HasRemaining   bool
	JobID          int
	JobName        string
	PrinterMessage string
}

func cleanStatusMessage(message string) string {
	message = strings.TrimSpace(message)
	if message == "" || strings.EqualFold(message, "OK") {
		return ""
	}
	return message
}

type statusResponse struct {
	Printer struct {
		State         string   `json:"state"`
		TempNozzle    *float64 `json:"temp_nozzle"`
		TargetNozzle  *float64 `json:"target_nozzle"`
		TempBed       *float64 `json:"temp_bed"`
		TargetBed     *float64 `json:"target_bed"`
		StatusPrinter *struct {
			OK      bool   `json:"ok"`
			Message string `json:"message"`
		} `json:"status_printer"`
	} `json:"printer"`
	Job *struct {
		ID            *int     `json:"id"`
		Progress      *float64 `json:"progress"`
		TimeRemaining *int     `json:"time_remaining"`
	} `json:"job"`
}

func FetchStatus(ctx context.Context, client *http.Client, cfg config.Config) (Snapshot, error) {
	var parsed statusResponse
	body, code, err := doDigest(ctx, client, http.MethodGet, printerURL(cfg, "/api/v1/status"), cfg.Username, cfg.Password, nil, nil)
	if err != nil {
		return Snapshot{}, fmt.Errorf("får ikke kontakt med %s (%s)", cfg.Title, cfg.IP)
	}
	if code == http.StatusUnauthorized {
		return Snapshot{}, fmt.Errorf("feil brukernavn eller passord")
	}
	if code != http.StatusOK {
		return Snapshot{}, fmt.Errorf("klarte ikke å lese status (HTTP %d)", code)
	}
	if err := json.Unmarshal([]byte(body), &parsed); err != nil || parsed.Printer.State == "" {
		return Snapshot{}, fmt.Errorf("uventet svar fra printeren")
	}

	s := Snapshot{Online: true, State: parsed.Printer.State}
	if parsed.Printer.TempNozzle != nil || parsed.Printer.TargetNozzle != nil || parsed.Printer.TempBed != nil || parsed.Printer.TargetBed != nil {
		s.HasTemps = true
	}
	if parsed.Printer.TempNozzle != nil {
		s.TempNozzle = *parsed.Printer.TempNozzle
	}
	if parsed.Printer.TargetNozzle != nil {
		s.TargetNozzle = *parsed.Printer.TargetNozzle
	}
	if parsed.Printer.TempBed != nil {
		s.TempBed = *parsed.Printer.TempBed
	}
	if parsed.Printer.TargetBed != nil {
		s.TargetBed = *parsed.Printer.TargetBed
	}
	if parsed.Printer.StatusPrinter != nil {
		s.PrinterMessage = cleanStatusMessage(parsed.Printer.StatusPrinter.Message)
	}
	if parsed.Job != nil {
		if parsed.Job.ID != nil {
			s.JobID = *parsed.Job.ID
		}
		if parsed.Job.Progress != nil {
			s.HasProgress = true
			s.Progress = *parsed.Job.Progress
		}
		if parsed.Job.TimeRemaining != nil {
			s.HasRemaining = true
			s.TimeRemaining = *parsed.Job.TimeRemaining
		}
	}
	return s, nil
}

func FetchJobName(ctx context.Context, client *http.Client, cfg config.Config) (string, error) {
	body, code, err := doDigest(ctx, client, http.MethodGet, printerURL(cfg, "/api/v1/job"), cfg.Username, cfg.Password, nil, nil)
	if err != nil {
		return "", err
	}
	if code == http.StatusNoContent || strings.TrimSpace(body) == "" {
		return "", nil
	}
	if code != http.StatusOK {
		return "", nil
	}
	var job struct {
		File *struct {
			DisplayName string `json:"display_name"`
			Name        string `json:"name"`
		} `json:"file"`
	}
	if json.Unmarshal([]byte(body), &job) != nil || job.File == nil {
		return "", nil
	}
	name := job.File.DisplayName
	if name == "" {
		name = job.File.Name
	}
	name = strings.ReplaceAll(name, "\\", "/")
	if i := strings.LastIndex(name, "/"); i >= 0 {
		name = name[i+1:]
	}
	return name, nil
}

func Preheat(ctx context.Context, client *http.Client, cfg config.Config) error {
	return uploadAndPrint(ctx, client, cfg, PreheatFilename, preheatGcode(cfg))
}

func HeatOff(ctx context.Context, client *http.Client, cfg config.Config) error {
	return uploadAndPrint(ctx, client, cfg, HeatOffFilename, heatOffGcode(cfg))
}

func uploadAndPrint(ctx context.Context, client *http.Client, cfg config.Config, filename, gcode string) error {
	status, err := FetchStatus(ctx, client, cfg)
	if err != nil {
		return err
	}
	if !CanPreheat(status.State) {
		return fmt.Errorf("%s er opptatt (%s)", cfg.Title, status.State)
	}
	fileURL := printerURL(cfg, "/api/v1/files/"+url.PathEscape(cfg.Storage)+"/"+filename)
	respBody, statusCode, err := putFile(ctx, client, fileURL, cfg, []byte(gcode))
	if err != nil {
		return fmt.Errorf("får ikke kontakt med %s (%s)", cfg.Title, cfg.IP)
	}
	if statusCode == http.StatusNotFound {
		hint := storageHint(client, "http://"+cfg.IP, cfg)
		return fmt.Errorf("fant ikke lagring %q på printeren.%s En USB-pinne må sitte i skriveren.", cfg.Storage, hint)
	}
	if statusCode == http.StatusUnauthorized {
		return fmt.Errorf("feil brukernavn eller passord")
	}
	if statusCode == http.StatusConflict {
		return fmt.Errorf("printeren avslo kommandoen (opptatt eller filen er låst). %s", oneLine(respBody))
	}
	if statusCode != http.StatusCreated && statusCode != http.StatusOK && statusCode != http.StatusNoContent {
		extra := oneLine(respBody)
		if extra == "" {
			return fmt.Errorf("printeren svarte HTTP %d", statusCode)
		}
		return fmt.Errorf("printeren svarte HTTP %d. %s", statusCode, extra)
	}
	return nil
}

func JobCommand(ctx context.Context, client *http.Client, cfg config.Config, id int, action string) error {
	if id <= 0 {
		return fmt.Errorf("ingen aktiv jobb")
	}
	var method, path string
	switch action {
	case "pause":
		method = http.MethodPut
		path = fmt.Sprintf("/api/v1/job/%d/pause", id)
	case "resume":
		method = http.MethodPut
		path = fmt.Sprintf("/api/v1/job/%d/resume", id)
	case "cancel":
		method = http.MethodDelete
		path = fmt.Sprintf("/api/v1/job/%d", id)
	default:
		return fmt.Errorf("ukjent handling")
	}
	body, code, err := doDigest(ctx, client, method, printerURL(cfg, path), cfg.Username, cfg.Password, nil, nil)
	if err != nil {
		return fmt.Errorf("får ikke kontakt med %s (%s)", cfg.Title, cfg.IP)
	}
	if code == http.StatusUnauthorized {
		return fmt.Errorf("feil brukernavn eller passord")
	}
	if code != http.StatusOK && code != http.StatusNoContent {
		extra := oneLine(body)
		if extra == "" {
			return fmt.Errorf("printeren svarte HTTP %d", code)
		}
		return fmt.Errorf("printeren svarte HTTP %d. %s", code, extra)
	}
	return nil
}

func printerURL(cfg config.Config, path string) string {
	return "http://" + cfg.IP + path
}
