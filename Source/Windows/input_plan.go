package main

const keyUp uint32 = 2
const extended uint32 = 1

type keyStroke struct {
	vk    uint16
	flags uint32
}

var keyCodes = map[string]keyStroke{
	"Left": {0x25, extended}, "Up": {0x26, extended}, "Right": {0x27, extended}, "Down": {0x28, extended},
	"Home": {0x24, extended}, "End": {0x23, extended}, "PageUp": {0x21, extended}, "PageDown": {0x22, extended}, "Delete": {0x2E, extended},
	"Enter": {0x0D, 0}, "Escape": {0x1B, 0}, "Backspace": {8, 0}, "Tab": {9, 0}, "Space": {32, 0},
	"F2": {0x71, 0}, "F5": {0x74, 0}, "F11": {0x7A, 0},
}
var shortcutCodes = map[string][2]keyStroke{
	"Ctrl+A": {{0xA2, 0}, {0x41, 0}}, "Ctrl+C": {{0xA2, 0}, {0x43, 0}}, "Ctrl+X": {{0xA2, 0}, {0x58, 0}}, "Ctrl+V": {{0xA2, 0}, {0x56, 0}},
	"Ctrl+Z": {{0xA2, 0}, {0x5A, 0}}, "Ctrl+Y": {{0xA2, 0}, {0x59, 0}}, "Ctrl+F": {{0xA2, 0}, {0x46, 0}}, "Ctrl+S": {{0xA2, 0}, {0x53, 0}},
	"Alt+Tab": {{0xA4, 0}, {9, 0}}, "Win+D": {{0x5B, extended}, {0x44, 0}}, "Win+E": {{0x5B, extended}, {0x45, 0}},
}

func released(k keyStroke) keyStroke { k.flags |= keyUp; return k }
func keyPlan(kind, name string) ([]keyStroke, bool) {
	if kind == "key" {
		k, ok := keyCodes[name]
		if !ok {
			return nil, false
		}
		return []keyStroke{k, released(k)}, true
	}
	if kind == "shortcut" {
		p, ok := shortcutCodes[name]
		if !ok {
			return nil, false
		}
		return []keyStroke{p[0], p[1], released(p[1]), released(p[0])}, true
	}
	return nil, false
}
func remainingHeld(plan []keyStroke, accepted int) []keyStroke {
	if accepted < 0 {
		return nil
	}
	if accepted > len(plan) {
		accepted = len(plan)
	}
	held := map[uint16]bool{}
	for _, k := range plan[:accepted] {
		if k.flags&keyUp != 0 {
			delete(held, k.vk)
		} else {
			held[k.vk] = true
		}
	}
	out := make([]keyStroke, 0, len(held))
	for i := accepted - 1; i >= 0; i-- {
		k := plan[i]
		if k.flags&keyUp == 0 && held[k.vk] {
			out = append(out, released(k))
			delete(held, k.vk)
		}
	}
	return out
}
