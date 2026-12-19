// +build windows

package tray

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"3dprint-tray/internal/alert"
	"3dprint-tray/internal/autostart"
	"3dprint-tray/internal/config"
	"3dprint-tray/internal/homeassistant"
	"3dprint-tray/internal/prusalink"
	"3dprint-tray/internal/pushover"
)

const (
	wmNull       = 0x0000
	wmDestroy    = 0x0002
	wmClose      = 0x0010
	wmEndSession = 0x0016
	wmLButtonUp  = 0x0202
	wmRButtonUp  = 0x0205
	wmUser       = 0x0400
	wmUpdate     = wmUser + 2

	nimAdd    = 0x00000000
	nimModify = 0x00000001
	nimDelete = 0x00000002

	nifMessage = 0x00000001
	nifIcon    = 0x00000002
	nifTip     = 0x00000004

	mfGrayed    = 0x00000001
	mfDisabled  = 0x00000002
	mfChecked   = 0x00000008
	mfPopup     = 0x00000010
	mfString    = 0x00000000
	mfSeparator = 0x00000800

	tpmBottomAlign = 0x0020
	tpmRightAlign  = 0x0008
	tpmNoNotify    = 0x0080
	tpmReturnCmd   = 0x0100

	csHRedraw = 0x0002
	csVRedraw = 0x0001

	imageIcon      = 1
	lrLoadFromFile = 0x00000010
	smCxSmIcon     = 49
	smCySmIcon     = 50
	idcArrow       = 32512

	errorAlreadyExists = 183
)

var errAlreadyRunning = errors.New("3dprint-tray kjører allerede. Ikonet ligger i systemkurven.")

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")

	pAppendMenu               = user32.NewProc("AppendMenuW")
	pCreatePopupMenu          = user32.NewProc("CreatePopupMenu")
	pCreateWindowEx           = user32.NewProc("CreateWindowExW")
	pDefWindowProc            = user32.NewProc("DefWindowProcW")
	pDestroyMenu              = user32.NewProc("DestroyMenu")
	pDestroyWindow            = user32.NewProc("DestroyWindow")
	pDispatchMessage          = user32.NewProc("DispatchMessageW")
	pAttachThreadInput        = user32.NewProc("AttachThreadInput")
	pGetCursorPos             = user32.NewProc("GetCursorPos")
	pGetForegroundWindow      = user32.NewProc("GetForegroundWindow")
	pGetMessage               = user32.NewProc("GetMessageW")
	pGetWindowThreadProcessId = user32.NewProc("GetWindowThreadProcessId")
	pGetSystemMetrics         = user32.NewProc("GetSystemMetrics")
	pLoadCursor               = user32.NewProc("LoadCursorW")
	pLoadImage                = user32.NewProc("LoadImageW")
	pMessageBox               = user32.NewProc("MessageBoxW")
	pPostMessage              = user32.NewProc("PostMessageW")
	pPostQuitMessage          = user32.NewProc("PostQuitMessage")
	pRegisterClass            = user32.NewProc("RegisterClassExW")
	pRegisterWindowMessage    = user32.NewProc("RegisterWindowMessageW")
	pSetForegroundWindow      = user32.NewProc("SetForegroundWindow")
	pSetProcessDPIAware       = user32.NewProc("SetProcessDPIAware")
	pShellExecute             = shell32.NewProc("ShellExecuteW")
	pShellNotifyIcon          = shell32.NewProc("Shell_NotifyIconW")
	pTrackPopupMenu           = user32.NewProc("TrackPopupMenu")
	pTranslateMessage         = user32.NewProc("TranslateMessage")
	pGetCurrentThreadId       = kernel32.NewProc("GetCurrentThreadId")
	pGetModuleHandle          = kernel32.NewProc("GetModuleHandleW")
	pCreateMutex              = kernel32.NewProc("CreateMutexW")
)

type wndClassEx struct {
	size       uint32
	style      uint32
	wndProc    uintptr
	clsExtra   int32
	wndExtra   int32
	instance   uintptr
	icon       uintptr
	cursor     uintptr
	background uintptr
	menuName   *uint16
	className  *uint16
	iconSm     uintptr
}

type notifyIconData struct {
	size            uint32
	wnd             uintptr
	id              uint32
	flags           uint32
	callbackMessage uint32
	icon            uintptr
	tip             [128]uint16
	state           uint32
	stateMask       uint32
	info            [256]uint16
	timeout         uint32
	infoTitle       [64]uint16
	infoFlags       uint32
	guidItem        [16]byte
	balloonIcon     uintptr
}

type point struct {
	x int32
	y int32
}

type winMsg struct {
	hwnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	pt      point
}

type app struct {
	cfg      config.Config
	client   *http.Client
	ctx      context.Context
	cancel   context.CancelFunc
	quitOnce sync.Once

	mu          sync.Mutex
	snap        prusalink.Snapshot
	notice      string
	noticeUntil time.Time
	busy        bool
	wake        chan struct{}
	icons       map[string]uintptr

	hwnd       uintptr
	wmTray     uintptr
	wmTaskbar  uintptr
	className  *uint16
	windowName *uint16
	class      wndClassEx

	nidMu   sync.Mutex
	nid     *notifyIconData
	removed bool

	watch alert.Watch
}

var (
	tray         *app
	trayCallback uintptr
)

func Run() error {
	if err := acquireInstance(); err != nil {
		return err
	}
	path, err := config.Find()
	if err != nil {
		return err
	}
	cfg, err := config.Load(path)
	if err != nil {
		return err
	}
	_ = autostart.Refresh()
	ctx, cancel := context.WithCancel(context.Background())
	tray = &app{
		cfg:    cfg,
		client: prusalink.NewClient(),
		ctx:    ctx,
		cancel: cancel,
		wake:   make(chan struct{}, 1),
		icons:  map[string]uintptr{},
	}
	trayCallback = syscall.NewCallback(trayWndProc)
	return tray.loop()
}

func trayWndProc(hwnd, msg, wparam, lparam uintptr) uintptr {
	if tray == nil {
		r, _, _ := pDefWindowProc.Call(hwnd, msg, wparam, lparam)
		return r
	}
	return tray.wndProc(hwnd, msg, wparam, lparam)
}

func (a *app) loop() error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	pSetProcessDPIAware.Call()
	if err := a.createWindow(); err != nil {
		return err
	}
	if err := a.addIcon(); err != nil {
		return err
	}
	go a.poll()
	err := a.messageLoop()
	a.removeIcon()
	return err
}

func (a *app) createWindow() error {
	hinst, _, err := pGetModuleHandle.Call(0)
	if hinst == 0 {
		return fmt.Errorf("klarte ikke å starte vinduet: %v", err)
	}
	cursor, _, _ := pLoadCursor.Call(0, uintptr(idcArrow))
	className, err := syscall.UTF16PtrFromString("PrintTray3D")
	if err != nil {
		return err
	}
	windowName, err := syscall.UTF16PtrFromString(a.cfg.Title)
	if err != nil {
		return err
	}
	a.className = className
	a.windowName = windowName
	a.class = wndClassEx{
		style:     csHRedraw | csVRedraw,
		wndProc:   trayCallback,
		instance:  hinst,
		cursor:    cursor,
		className: className,
	}
	a.class.size = uint32(unsafe.Sizeof(a.class))
	atom, _, err := pRegisterClass.Call(uintptr(unsafe.Pointer(&a.class)))
	runtime.KeepAlive(&a.class)
	if atom == 0 {
		return fmt.Errorf("klarte ikke å registrere vinduet: %v", err)
	}
	hwnd, _, err := pCreateWindowEx.Call(
		0,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(windowName)),
		0,
		0, 0, 0, 0,
		0, 0,
		hinst,
		0,
	)
	runtime.KeepAlive(className)
	runtime.KeepAlive(windowName)
	if hwnd == 0 {
		return fmt.Errorf("klarte ikke å lage vinduet: %v", err)
	}
	a.hwnd = hwnd
	a.wmTray = wmUser + 1
	taskbar, _ := syscall.UTF16PtrFromString("TaskbarCreated")
	msg, _, _ := pRegisterWindowMessage.Call(uintptr(unsafe.Pointer(taskbar)))
	runtime.KeepAlive(taskbar)
	a.wmTaskbar = msg
	a.nid = &notifyIconData{
		wnd:             hwnd,
		id:              1,
		callbackMessage: uint32(a.wmTray),
	}
	return nil
}

func (a *app) addIcon() error {
	h, err := a.iconHandle(kindOffline, -1)
	if err != nil {
		return err
	}
	a.nidMu.Lock()
	defer a.nidMu.Unlock()
	a.nid.icon = h
	setTip(a.nid, a.cfg.Title+" · Kobler til …")
	a.nid.flags = nifMessage | nifIcon | nifTip
	return shellNotify(nimAdd, a.nid)
}

func (a *app) messageLoop() error {
	for {
		var m winMsg
		ret, _, err := pGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		switch int32(ret) {
		case -1:
			return fmt.Errorf("meldingsløkke: %v", err)
		case 0:
			return nil
		default:
			pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
			pDispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
		}
	}
}

func (a *app) wndProc(hwnd, msg, wparam, lparam uintptr) uintptr {
	switch msg {
	case wmClose:
		a.requestQuit()
		a.removeIcon()
		pDestroyWindow.Call(hwnd)
		return 0
	case wmDestroy:
		pPostQuitMessage.Call(0)
		return 0
	case wmEndSession:
		a.requestQuit()
		a.removeIcon()
		pPostQuitMessage.Call(0)
		return 0
	case a.wmTray:
		switch lparam {
		case wmLButtonUp, wmRButtonUp:
			a.showMenu()
		}
		return 0
	case wmUpdate:
		a.applyIcon()
		return 0
	default:
		if a.wmTaskbar != 0 && msg == a.wmTaskbar {
			a.readdIcon()
			return 0
		}
		r, _, _ := pDefWindowProc.Call(hwnd, msg, wparam, lparam)
		return r
	}
}

func (a *app) showMenu() {
	snap, notice, busy := a.current()
	on, _ := autostart.Enabled()
	v := buildView(a.cfg, snap, notice, busy, on)
	menu, _, _ := pCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	appendMenuLines(menu, v.lines)
	var pt point
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	focusWindow(a.hwnd)
	cmd, _, _ := pTrackPopupMenu.Call(
		menu,
		tpmRightAlign|tpmBottomAlign|tpmReturnCmd|tpmNoNotify,
		uintptr(pt.x),
		uintptr(pt.y),
		0,
		a.hwnd,
		0,
	)
	pDestroyMenu.Call(menu)
	pPostMessage.Call(a.hwnd, wmNull, 0, 0)
	if cmd != 0 {
		a.onCommand(int(cmd))
	}
}

func appendMenuLines(menu uintptr, lines []menuLine) {
	for _, line := range lines {
		if line.separator {
			pAppendMenu.Call(menu, mfSeparator, 0, 0)
			continue
		}
		text, err := syscall.UTF16PtrFromString(line.text)
		if err != nil {
			continue
		}
		if len(line.children) > 0 {
			sub, _, _ := pCreatePopupMenu.Call()
			if sub == 0 {
				continue
			}
			appendMenuLines(sub, line.children)
			flags := uintptr(mfString | mfPopup)
			if line.disabled {
				flags |= mfGrayed | mfDisabled
			}
			pAppendMenu.Call(menu, flags, sub, uintptr(unsafe.Pointer(text)))
			runtime.KeepAlive(text)
			continue
		}
		flags := uintptr(mfString)
		if line.disabled {
			flags |= mfGrayed | mfDisabled
		}
		if line.checked {
			flags |= mfChecked
		}
		pAppendMenu.Call(menu, flags, uintptr(line.id), uintptr(unsafe.Pointer(text)))
		runtime.KeepAlive(text)
	}
}

func (a *app) onCommand(id int) {
	switch id {
	case idQuit:
		a.requestQuit()
		pPostMessage.Call(a.hwnd, wmClose, 0, 0)
	case idAutostart:
		on, err := autostart.Enabled()
		if err != nil {
			a.note(err.Error())
			return
		}
		if err := autostart.Set(!on); err != nil {
			a.note(err.Error())
			return
		}
		if on {
			a.note("Starter ikke lenger med Windows.")
		} else {
			a.note("Starter med Windows.")
		}
	case idOpen:
		openBrowser("http://" + a.cfg.IP + "/")
	case idRefresh:
		a.poke()
	case idPowerOn:
		if a.cfg.HAEnabled() {
			a.startAction("Slår på printeren …", "Printeren er på.", func() error {
				if err := homeassistant.TurnOn(a.ctx, nil, a.cfg.HAURL, a.cfg.HAToken, a.cfg.HASwitch); err != nil {
					return err
				}
				return waitForPrinter(a.ctx, a.client, a.cfg)
			})
		}
	case idPowerOff:
		if a.cfg.HAEnabled() {
			a.startAction("Slår av printeren …", "Printeren er slått av.", func() error {
				return homeassistant.TurnOff(a.ctx, nil, a.cfg.HAURL, a.cfg.HAToken, a.cfg.HASwitch)
			})
		}
	case idPreheat:
		msg := "Forvarming er startet."
		if a.cfg.TimerMinutes > 0 {
			msg = fmt.Sprintf("Forvarming er startet. Varmen står på i %d minutter.", a.cfg.TimerMinutes)
		}
		a.runOwnJob("Forvarmer …", msg, func() error {
			return prusalink.Preheat(a.ctx, a.client, a.cfg)
		})
	case idHeatOff:
		a.runOwnJob("Slår av varmen …", "Varmen slås av.", func() error {
			return prusalink.HeatOff(a.ctx, a.client, a.cfg)
		})
	case idTestPush:
		if a.cfg.PushoverEnabled() {
			a.note("Sender testvarsel …")
			a.sendPush(alert.Event{Kind: alert.KindTest})
		}
	case idPause:
		a.mu.Lock()
		jobID := a.snap.JobID
		paused := strings.EqualFold(a.snap.State, "PAUSED")
		a.mu.Unlock()
		if paused {
			a.startAction("Fortsetter …", "Fortsetter.", func() error {
				return prusalink.JobCommand(a.ctx, a.client, a.cfg, jobID, "resume")
			})
			return
		}
		a.startAction("Setter på pause …", "Satt på pause.", func() error {
			a.watch.MuteNextPause()
			err := prusalink.JobCommand(a.ctx, a.client, a.cfg, jobID, "pause")
			if err != nil {
				a.watch.CancelMutePause()
			}
			return err
		})
	case idCancel:
		a.mu.Lock()
		jobID := a.snap.JobID
		a.mu.Unlock()
		a.startAction("Avbryter …", "Jobben er avbrutt.", func() error {
			return prusalink.JobCommand(a.ctx, a.client, a.cfg, jobID, "cancel")
		})
	}
}

func waitForPrinter(ctx context.Context, client *http.Client, cfg config.Config) error {
	deadline := time.Now().Add(2 * time.Minute)
	for {
		reqCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
		_, err := prusalink.FetchStatus(reqCtx, client, cfg)
		cancel()
		if err == nil {
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("printeren svarer ikke ennå")
		}
		timer := time.NewTimer(3 * time.Second)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
}

func (a *app) runOwnJob(pending, success string, fn func() error) {
	a.startAction(pending, success, func() error {
		a.watch.MuteNextFinish()
		err := fn()
		if err != nil {
			a.watch.CancelMuteFinish()
		}
		return err
	})
}

func (a *app) startAction(pending, success string, fn func() error) {
	a.mu.Lock()
	if a.busy {
		a.mu.Unlock()
		return
	}
	a.busy = true
	a.notice = pending
	a.noticeUntil = time.Time{}
	a.mu.Unlock()
	a.postUpdate()
	go func() {
		err := fn()
		a.mu.Lock()
		a.busy = false
		if a.ctx.Err() != nil {
			a.notice = ""
			a.mu.Unlock()
			return
		}
		if err != nil {
			a.notice = err.Error()
		} else {
			a.notice = success
		}
		a.noticeUntil = time.Now().Add(12 * time.Second)
		a.mu.Unlock()
		a.postUpdate()
		a.poke()
	}()
}

func (a *app) poll() {
	var (
		failWait time.Duration
		jobName  string
		jobFor   int
	)
	for {
		if a.ctx.Err() != nil {
			return
		}
		reqCtx, cancel := context.WithTimeout(a.ctx, 8*time.Second)
		snap, err := prusalink.FetchStatus(reqCtx, a.client, a.cfg)
		if err == nil && snap.JobID > 0 && snap.JobID != jobFor {
			if name, nerr := prusalink.FetchJobName(reqCtx, a.client, a.cfg); nerr == nil {
				jobName = name
				jobFor = snap.JobID
			}
		}
		cancel()
		if a.ctx.Err() != nil {
			return
		}

		wait := 3 * time.Second
		if err != nil {
			a.publishOffline(err)
			if failWait < 3*time.Second {
				failWait = 3 * time.Second
			} else if failWait < 30*time.Second {
				failWait *= 2
				if failWait > 30*time.Second {
					failWait = 30 * time.Second
				}
			}
			wait = failWait
		} else {
			failWait = 0
			if snap.JobID == 0 {
				jobName = ""
				jobFor = 0
			}
			snap.JobName = jobName
			if a.cfg.PushoverEnabled() {
				for _, ev := range a.watch.Observe(snap) {
					a.sendPush(ev)
				}
			}
			a.publish(snap)
		}

		timer := time.NewTimer(wait)
		select {
		case <-a.ctx.Done():
			timer.Stop()
			return
		case <-a.wake:
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
		case <-timer.C:
		}
	}
}

func (a *app) publish(s prusalink.Snapshot) {
	a.mu.Lock()
	a.snap = s
	a.mu.Unlock()
	a.postUpdate()
}

func (a *app) publishOffline(err error) {
	a.mu.Lock()
	a.snap.Online = false
	a.snap.Err = err.Error()
	a.mu.Unlock()
	a.postUpdate()
}

func (a *app) current() (prusalink.Snapshot, string, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.busy && !a.noticeUntil.IsZero() && time.Now().After(a.noticeUntil) {
		a.notice = ""
		a.noticeUntil = time.Time{}
	}
	return a.snap, a.notice, a.busy
}

func (a *app) note(text string) {
	a.mu.Lock()
	a.notice = text
	a.noticeUntil = time.Now().Add(12 * time.Second)
	a.mu.Unlock()
	a.postUpdate()
}

func (a *app) sendPush(ev alert.Event) {
	msg := alert.Format(a.cfg, ev)
	go func() {
		var err error
		for attempt := 0; attempt < 2; attempt++ {
			if attempt > 0 {
				select {
				case <-time.After(3 * time.Second):
				case <-a.ctx.Done():
					return
				}
			}
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			err = pushover.Send(ctx, nil, a.cfg.PushoverUser, a.cfg.PushoverToken, msg)
			cancel()
			if err == nil || pushover.Rejected(err) {
				break
			}
		}
		if a.ctx.Err() != nil {
			return
		}
		if err != nil {
			a.note("Pushover: " + oneLine(err.Error()))
			return
		}
		if ev.Kind == alert.KindTest {
			a.note("Testvarsel sendt.")
		}
	}()
}

func (a *app) poke() {
	select {
	case a.wake <- struct{}{}:
	default:
	}
}

func (a *app) postUpdate() {
	if a.hwnd != 0 {
		pPostMessage.Call(a.hwnd, wmUpdate, 0, 0)
	}
}

func (a *app) requestQuit() {
	a.quitOnce.Do(func() {
		a.cancel()
	})
}

func (a *app) applyIcon() {
	snap, notice, busy := a.current()
	on, _ := autostart.Enabled()
	v := buildView(a.cfg, snap, notice, busy, on)
	h, err := a.iconHandle(v.kind, iconBucket(v.progress))
	a.nidMu.Lock()
	defer a.nidMu.Unlock()
	if a.nid == nil || a.removed {
		return
	}
	if err == nil && h != 0 {
		a.nid.icon = h
	}
	setTip(a.nid, v.tooltip)
	a.nid.flags = nifMessage | nifIcon | nifTip
	shellNotify(nimModify, a.nid)
}

func (a *app) readdIcon() {
	a.nidMu.Lock()
	if a.nid != nil && !a.removed {
		if err := shellNotify(nimAdd, a.nid); err != nil {
			shellNotify(nimModify, a.nid)
		}
	}
	a.nidMu.Unlock()
	a.applyIcon()
}

func (a *app) removeIcon() {
	a.nidMu.Lock()
	defer a.nidMu.Unlock()
	if a.nid == nil || a.removed {
		return
	}
	shellNotify(nimDelete, a.nid)
	a.removed = true
}

func (a *app) iconHandle(kind iconKind, progress int) (uintptr, error) {
	key := fmt.Sprintf("%d-%d", kind, progress)
	a.mu.Lock()
	if h := a.icons[key]; h != 0 {
		a.mu.Unlock()
		return h, nil
	}
	a.mu.Unlock()

	h, err := loadTrayIcon(kind, progress)
	if err != nil {
		return 0, err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if existing := a.icons[key]; existing != 0 {
		return existing, nil
	}
	a.icons[key] = h
	return h, nil
}

func loadTrayIcon(kind iconKind, progress int) (uintptr, error) {
	ico := trayICO(kindColor(kind), progress)
	path := filepath.Join(os.TempDir(), fmt.Sprintf("3dprint-tray-%d-%d.ico", kind, progress))
	if err := os.WriteFile(path, ico, 0644); err != nil {
		return 0, err
	}
	ptr, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return 0, err
	}
	cx, _, _ := pGetSystemMetrics.Call(smCxSmIcon)
	cy, _, _ := pGetSystemMetrics.Call(smCySmIcon)
	h, _, callErr := pLoadImage.Call(0, uintptr(unsafe.Pointer(ptr)), imageIcon, cx, cy, lrLoadFromFile)
	runtime.KeepAlive(ptr)
	if h == 0 {
		return 0, fmt.Errorf("klarte ikke å lage ikon: %v", callErr)
	}
	return h, nil
}

func focusWindow(hwnd uintptr) {
	fg, _, _ := pGetForegroundWindow.Call()
	fgThread, _, _ := pGetWindowThreadProcessId.Call(fg, 0)
	ourThread, _, _ := pGetCurrentThreadId.Call()
	if fgThread != 0 && fgThread != ourThread {
		pAttachThreadInput.Call(ourThread, fgThread, 1)
		pSetForegroundWindow.Call(hwnd)
		pAttachThreadInput.Call(ourThread, fgThread, 0)
		return
	}
	pSetForegroundWindow.Call(hwnd)
}

func setTip(nid *notifyIconData, text string) {
	for i := range nid.tip {
		nid.tip[i] = 0
	}
	u, err := syscall.UTF16FromString(truncate(text, 127))
	if err != nil || len(u) == 0 {
		return
	}
	if len(u) > len(nid.tip) {
		u = append(u[:len(nid.tip)-1], 0)
	}
	copy(nid.tip[:], u)
}

func shellNotify(msg uintptr, nid *notifyIconData) error {
	nid.size = uint32(unsafe.Sizeof(*nid))
	r, _, err := pShellNotifyIcon.Call(msg, uintptr(unsafe.Pointer(nid)))
	if r == 0 {
		if errno, ok := err.(syscall.Errno); ok && errno != 0 {
			return errno
		}
		return errors.New("Shell_NotifyIcon feilet")
	}
	return nil
}

func acquireInstance() error {
	name, err := syscall.UTF16PtrFromString(`Local\PrintTray3D`)
	if err != nil {
		return err
	}
	handle, _, callErr := pCreateMutex.Call(0, 0, uintptr(unsafe.Pointer(name)))
	runtime.KeepAlive(name)
	if handle == 0 {
		return fmt.Errorf("klarte ikke å starte: %v", callErr)
	}
	if errno, ok := callErr.(syscall.Errno); ok && errno == errorAlreadyExists {
		syscall.CloseHandle(syscall.Handle(handle))
		return errAlreadyRunning
	}
	return nil
}

func ShowError(text string) {
	title, _ := syscall.UTF16PtrFromString("3dprint-tray")
	body, _ := syscall.UTF16PtrFromString(text)
	const mbIconError = 0x00000010
	pMessageBox.Call(0, uintptr(unsafe.Pointer(body)), uintptr(unsafe.Pointer(title)), mbIconError)
	runtime.KeepAlive(title)
	runtime.KeepAlive(body)
}

func openBrowser(raw string) {
	verb, _ := syscall.UTF16PtrFromString("open")
	file, _ := syscall.UTF16PtrFromString(raw)
	pShellExecute.Call(0, uintptr(unsafe.Pointer(verb)), uintptr(unsafe.Pointer(file)), 0, 0, 1)
	runtime.KeepAlive(verb)
	runtime.KeepAlive(file)
}
