package alert

import (
	"strings"
	"sync"

	"3dprint-tray/internal/config"
	"3dprint-tray/internal/prusalink"
	"3dprint-tray/internal/pushover"
)

type Kind int

const (
	KindFinished Kind = iota
	KindAttention
	KindError
	KindTest
)

type Event struct {
	Kind    Kind
	JobName string
	Detail  string
}

type Watch struct {
	mu         sync.Mutex
	ready      bool
	state      string
	jobName    string
	message    string
	muteFinish bool
	mutePause  bool
	holdPause  bool
}

func (w *Watch) MuteNextFinish() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if isActive(w.state) {
		return
	}
	w.muteFinish = true
}

func (w *Watch) CancelMuteFinish() {
	w.mu.Lock()
	w.muteFinish = false
	w.mu.Unlock()
}

func (w *Watch) MuteNextPause() {
	w.mu.Lock()
	w.mutePause = true
	w.mu.Unlock()
}

func (w *Watch) CancelMutePause() {
	w.mu.Lock()
	w.mutePause = false
	w.mu.Unlock()
}

func (w *Watch) Observe(s prusalink.Snapshot) []Event {
	w.mu.Lock()
	defer w.mu.Unlock()
	if !s.Online {
		return nil
	}
	state := strings.ToUpper(strings.TrimSpace(s.State))
	msg := cleanMessage(s.PrinterMessage)
	if !w.ready {
		w.ready = true
		if state == "FINISHED" {
			w.muteFinish = false
		}
		w.capture(state, s, msg)
		return nil
	}

	job := s.JobName
	if job == "" {
		job = w.jobName
	}

	suppressPause := false
	if w.mutePause {
		switch state {
		case "PAUSED":
			if w.state != "PAUSED" {
				suppressPause = true
				w.holdPause = true
			}
			w.mutePause = false
		case "PRINTING", "BUSY":
		default:
			w.mutePause = false
		}
	}
	suppressMessage := false
	if w.holdPause {
		if state != "PAUSED" {
			w.holdPause = false
		} else if msg != "" && msg != w.message {
			w.holdPause = false
			suppressMessage = true
		}
	}

	var events []Event
	switch {
	case state == "FINISHED" && w.state != "FINISHED" && isActive(w.state):
		own := w.muteFinish || prusalink.IsOwnJob(job)
		w.muteFinish = false
		if !own {
			events = append(events, Event{Kind: KindFinished, JobName: job})
		}
	case state == "ATTENTION" && w.state != "ATTENTION":
		if msg == "" || msg != w.message {
			events = append(events, Event{Kind: KindAttention, JobName: job, Detail: msg})
		}
	case state == "ERROR" && w.state != "ERROR":
		events = append(events, Event{Kind: KindError, JobName: job, Detail: msg})
	case state == "PAUSED" && w.state != "PAUSED" && !suppressPause && msg != "" && msg != w.message:
		events = append(events, Event{Kind: KindAttention, JobName: job, Detail: msg})
	case !suppressPause && !suppressMessage && msg != "" && msg != w.message && isActive(w.state) && isActive(state):
		events = append(events, Event{Kind: KindAttention, JobName: job, Detail: msg})
	}
	if w.muteFinish && state != w.state && (state == "IDLE" || state == "READY" || state == "STOPPED") {
		w.muteFinish = false
	}

	w.capture(state, s, msg)
	return events
}

func (w *Watch) capture(state string, s prusalink.Snapshot, msg string) {
	w.state = state
	if s.JobName != "" {
		w.jobName = s.JobName
	} else if s.JobID == 0 && (state == "IDLE" || state == "READY" || state == "STOPPED") {
		w.jobName = ""
	}
	w.message = msg
}

func Format(cfg config.Config, e Event) pushover.Message {
	title := cfg.Title
	if title == "" {
		title = "Printer"
	}
	msg := pushover.Message{Title: title}
	if cfg.IP != "" {
		msg.URL = "http://" + cfg.IP + "/"
		msg.URLTitle = "PrusaLink"
	}
	switch e.Kind {
	case KindFinished:
		msg.Message = withDetail("Print ferdig", e.JobName)
	case KindError:
		msg.Priority = pushover.PriorityHigh
		msg.Message = withDetail("Feil", detail(e.Detail, e.JobName))
	case KindTest:
		msg.Message = "Testvarsel. Pushover er koblet til."
	default:
		msg.Priority = pushover.PriorityHigh
		msg.Message = withDetail("Trenger tilsyn", detail(e.Detail, e.JobName))
	}
	return msg
}

func detail(message, job string) string {
	message = cleanMessage(message)
	job = strings.TrimSpace(job)
	if message != "" && job != "" && !strings.Contains(message, job) {
		return message + " (" + job + ")"
	}
	if message != "" {
		return message
	}
	return job
}

func withDetail(lead, extra string) string {
	if extra == "" {
		return lead + "."
	}
	return lead + ": " + extra
}

func cleanMessage(message string) string {
	message = strings.Join(strings.Fields(message), " ")
	if strings.EqualFold(message, "OK") {
		return ""
	}
	return message
}

func isActive(state string) bool {
	switch state {
	case "PRINTING", "PAUSED", "ATTENTION", "BUSY":
		return true
	default:
		return false
	}
}
