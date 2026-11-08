package tray

import (
	"encoding/binary"
	"image/color"
	"testing"
)

func TestBadgeAndICO(t *testing.T) {
	img := drawBadge(32, kindColor(kindIdle), -1)
	c := img.NRGBAAt(16, 16)
	if c.A < 200 || c.G < c.R {
		t.Fatalf("center %+v", c)
	}
	edge := img.NRGBAAt(0, 0)
	if edge.A != 0 {
		t.Fatalf("corner should be transparent, alpha %d", edge.A)
	}

	b := trayICO(color.NRGBA{R: 20, G: 180, B: 70, A: 255}, 40)
	if len(b) < 22 || b[2] != 1 || b[4] != 2 {
		t.Fatalf("header %v", b[:6])
	}
	if b[6] != 16 || b[22] != 32 {
		t.Fatalf("sizes %d %d", b[6], b[22])
	}
	off := binary.LittleEndian.Uint32(b[18:22])
	if int(off) >= len(b)-4 || b[off] != 0x89 || b[off+1] != 'P' {
		t.Fatal("icon image is not a PNG")
	}
}

func TestIconBucket(t *testing.T) {
	if iconBucket(-1) != -1 || iconBucket(0) != 0 || iconBucket(42) != 40 || iconBucket(100) != 100 {
		t.Fatalf("buckets %d %d %d %d", iconBucket(-1), iconBucket(0), iconBucket(42), iconBucket(100))
	}
}
