package tray

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"math"
)

func kindColor(kind iconKind) color.NRGBA {
	switch kind {
	case kindIdle:
		return color.NRGBA{R: 34, G: 197, B: 94, A: 255}
	case kindHeating:
		return color.NRGBA{R: 249, G: 115, B: 22, A: 255}
	case kindHot:
		return color.NRGBA{R: 220, G: 38, B: 38, A: 255}
	case kindCooling:
		return color.NRGBA{R: 56, G: 189, B: 248, A: 255}
	case kindPrinting:
		return color.NRGBA{R: 37, G: 99, B: 235, A: 255}
	case kindPaused:
		return color.NRGBA{R: 202, G: 138, B: 4, A: 255}
	case kindError:
		return color.NRGBA{R: 185, G: 28, B: 28, A: 255}
	case kindAttention:
		return color.NRGBA{R: 217, G: 119, B: 6, A: 255}
	case kindBusy:
		return color.NRGBA{R: 124, G: 58, B: 237, A: 255}
	default:
		return color.NRGBA{R: 107, G: 114, B: 128, A: 255}
	}
}

func trayICO(col color.NRGBA, progress int) []byte {
	return encodeICO(drawBadge(16, col, progress), drawBadge(32, col, progress))
}

func drawBadge(size int, col color.NRGBA, progress int) *image.NRGBA {
	const scale = 4
	bigN := size * scale
	big := image.NewNRGBA(image.Rect(0, 0, bigN, bigN))
	cx := float64(bigN) / 2
	cy := float64(bigN) / 2
	outer := float64(bigN) * 0.47
	inner := outer - float64(bigN)*0.13
	discR := outer * 0.84
	if progress >= 0 {
		discR = inner
	}
	for y := 0; y < bigN; y++ {
		for x := 0; x < bigN; x++ {
			dx := float64(x) + 0.5 - cx
			dy := float64(y) + 0.5 - cy
			dist := math.Hypot(dx, dy)
			c := color.NRGBA{}
			if discA := cover(dist, discR); discA > 0 {
				c = color.NRGBA{R: col.R, G: col.G, B: col.B, A: uint8(discA*255 + 0.5)}
			}
			if progress >= 0 {
				if ringA := cover(dist, outer) * (1 - cover(dist, inner)); ringA > 0 {
					shade := 0.32
					ang := math.Atan2(dx, -dy)
					if ang < 0 {
						ang += 2 * math.Pi
					}
					if progress >= 100 || ang/(2*math.Pi) <= float64(progress)/100 {
						shade = 1
					}
					c = over(color.NRGBA{R: 255, G: 255, B: 255, A: uint8(ringA*shade*255 + 0.5)}, c)
				}
			}
			if c.A > 0 {
				big.SetNRGBA(x, y, c)
			}
		}
	}
	return downsample(big, size, scale)
}

func cover(dist, radius float64) float64 {
	d := radius - dist
	switch {
	case d >= 1:
		return 1
	case d <= -1:
		return 0
	default:
		return (d + 1) / 2
	}
}

func over(src, dst color.NRGBA) color.NRGBA {
	sa := float64(src.A) / 255
	da := float64(dst.A) / 255
	outA := sa + da*(1-sa)
	if outA <= 0 {
		return color.NRGBA{}
	}
	r := (float64(src.R)*sa + float64(dst.R)*da*(1-sa)) / outA
	g := (float64(src.G)*sa + float64(dst.G)*da*(1-sa)) / outA
	b := (float64(src.B)*sa + float64(dst.B)*da*(1-sa)) / outA
	return color.NRGBA{
		R: uint8(r + 0.5),
		G: uint8(g + 0.5),
		B: uint8(b + 0.5),
		A: uint8(outA*255 + 0.5),
	}
}

func downsample(src *image.NRGBA, size, scale int) *image.NRGBA {
	dst := image.NewNRGBA(image.Rect(0, 0, size, size))
	n := float64(scale * scale)
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			var rs, gs, bs, as float64
			for yy := 0; yy < scale; yy++ {
				for xx := 0; xx < scale; xx++ {
					c := src.NRGBAAt(x*scale+xx, y*scale+yy)
					a := float64(c.A) / 255
					as += a
					rs += float64(c.R) * a
					gs += float64(c.G) * a
					bs += float64(c.B) * a
				}
			}
			if as == 0 {
				continue
			}
			dst.SetNRGBA(x, y, color.NRGBA{
				R: uint8(rs/as + 0.5),
				G: uint8(gs/as + 0.5),
				B: uint8(bs/as + 0.5),
				A: uint8(as/n*255 + 0.5),
			})
		}
	}
	return dst
}

func encodeICO(imgs ...image.Image) []byte {
	const (
		header = 6
		entry  = 16
	)
	pngs := make([][]byte, len(imgs))
	for i, img := range imgs {
		var b bytes.Buffer
		if err := png.Encode(&b, img); err != nil {
			return nil
		}
		pngs[i] = b.Bytes()
	}
	buf := bytes.NewBuffer(make([]byte, 0, header+entry*len(imgs)+4096))
	write16(buf, 0)
	write16(buf, 1)
	write16(buf, uint16(len(imgs)))
	offset := header + entry*len(imgs)
	for i, img := range imgs {
		b := img.Bounds()
		w, h := b.Dx(), b.Dy()
		wb, hb := byte(w), byte(h)
		if w >= 256 {
			wb = 0
		}
		if h >= 256 {
			hb = 0
		}
		buf.WriteByte(wb)
		buf.WriteByte(hb)
		buf.WriteByte(0)
		buf.WriteByte(0)
		write16(buf, 1)
		write16(buf, 32)
		write32(buf, uint32(len(pngs[i])))
		write32(buf, uint32(offset))
		offset += len(pngs[i])
	}
	for _, p := range pngs {
		buf.Write(p)
	}
	return buf.Bytes()
}

func write16(buf *bytes.Buffer, v uint16) {
	var b [2]byte
	binary.LittleEndian.PutUint16(b[:], v)
	buf.Write(b[:])
}

func write32(buf *bytes.Buffer, v uint32) {
	var b [4]byte
	binary.LittleEndian.PutUint32(b[:], v)
	buf.Write(b[:])
}
