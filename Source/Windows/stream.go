package main

import "time"

type ScreenProfile struct {
	Name                         string
	MaxWidth, MaxHeight, Quality int
	MinInterval                  time.Duration
}

func screenProfile(name string) (ScreenProfile, bool) {
	switch name {
	case "eco":
		return ScreenProfile{"eco", 640, 480, 50, 500 * time.Millisecond}, true
	case "", "smooth":
		return ScreenProfile{"smooth", 960, 720, 60, 200 * time.Millisecond}, true
	case "detail":
		return ScreenProfile{"detail", 1280, 720, 80, 333 * time.Millisecond}, true
	}
	return ScreenProfile{}, false
}
func fitDimensions(sw, sh int, p ScreenProfile) (int, int) {
	if sw < 1 || sh < 1 || p.MaxWidth < 1 || p.MaxHeight < 1 {
		return 0, 0
	}
	w, h := sw, sh
	if w > p.MaxWidth {
		w = p.MaxWidth
		h = sh * w / sw
	}
	if h > p.MaxHeight {
		h = p.MaxHeight
		w = sw * h / sh
	}
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	return w, h
}
