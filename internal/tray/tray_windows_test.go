// +build windows

package tray

import (
	"testing"
	"unsafe"
)

func TestLoadTrayIcon(t *testing.T) {
	h, err := loadTrayIcon(kindPrinting, 40)
	if err != nil || h == 0 {
		t.Fatal(err)
	}
}

func TestWinStructSizes(t *testing.T) {
	if unsafe.Sizeof(notifyIconData{}) != 976 {
		t.Fatalf("notifyIconData size %d, want 976", unsafe.Sizeof(notifyIconData{}))
	}
	if unsafe.Sizeof(wndClassEx{}) != 80 {
		t.Fatalf("wndClassEx size %d, want 80", unsafe.Sizeof(wndClassEx{}))
	}
	if unsafe.Sizeof(winMsg{}) != 48 {
		t.Fatalf("winMsg size %d, want 48", unsafe.Sizeof(winMsg{}))
	}
	var nid notifyIconData
	if unsafe.Offsetof(nid.wnd) != 8 || unsafe.Offsetof(nid.icon) != 32 || unsafe.Offsetof(nid.tip) != 40 || unsafe.Offsetof(nid.balloonIcon) != 968 {
		t.Fatalf("notify offsets wnd=%d icon=%d tip=%d balloon=%d",
			unsafe.Offsetof(nid.wnd), unsafe.Offsetof(nid.icon), unsafe.Offsetof(nid.tip), unsafe.Offsetof(nid.balloonIcon))
	}
	var msg winMsg
	if unsafe.Offsetof(msg.message) != 8 || unsafe.Offsetof(msg.wParam) != 16 || unsafe.Offsetof(msg.pt) != 36 {
		t.Fatalf("msg offsets message=%d wParam=%d pt=%d", unsafe.Offsetof(msg.message), unsafe.Offsetof(msg.wParam), unsafe.Offsetof(msg.pt))
	}
}
