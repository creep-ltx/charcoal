package main

import "testing"

// Every spot of the frame strip and of the layer panel can be clicked, on any
// frame and layer: a button that changes the list (Delete, Merge, New) leaves
// the rest of the pass drawing the list as it now is. (0.1b14 ended with "index
// out of range" when the strip's Delete was clicked.)
func TestClickEverySpot(t *testing.T) {
	build := func(frames, layers, cur int) *App {
		a := testApp(t, "pc")
		for i := 1; i < frames; i++ {
			a.newFrame()
		}
		for i := 1; i < layers; i++ {
			a.newLayer(false)
		}
		a.goFrame(cur)
		return a
	}
	u := &UI{fb: &FB{}}
	u.fb.resize(700, 300)
	for _, c := range []struct{ frames, layers int }{{1, 1}, {2, 1}, {3, 1}, {1, 2}, {1, 3}, {3, 2}, {40, 1}} {
		for cur := 0; cur < min(c.frames, 3); cur++ {
			at := cur * (c.frames - 1) / max(1, min(c.frames, 3)-1) // first, middle, last
			strip := Rect{0, 0, 700, gadH + 3}
			for x := 2; x < strip.w; x += 5 {
				a := build(c.frames, c.layers, at)
				u.mx, u.my = x, strip.h/2
				u.click = &Click{x: x, y: strip.h / 2, button: 1}
				a.drawStrip(u, strip)
				u.click = nil
				a.drawStrip(u, strip) // and the pass after it
			}
			bottom := build(c.frames, c.layers, at).drawLayers(u, 0, 0, 300)
			for y := 2; y < bottom+gadH; y += 6 {
				for x := 2; x < 300; x += 5 {
					a := build(c.frames, c.layers, at)
					u.mx, u.my = x, y
					u.click = &Click{x: x, y: y, button: 1}
					a.drawLayers(u, 0, 0, 300)
					u.click = nil
					a.drawLayers(u, 0, 0, 300)
				}
			}
		}
	}
}
