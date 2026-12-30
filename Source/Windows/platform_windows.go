//go:build windows

package main

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"
)

var user32 = syscall.NewLazyDLL("user32.dll")
var gdi32 = syscall.NewLazyDLL("gdi32.dll")
var kernel32 = syscall.NewLazyDLL("kernel32.dll")

func u(name string) *syscall.LazyProc { return user32.NewProc(name) }
func g(name string) *syscall.LazyProc { return gdi32.NewProc(name) }
func k(name string) *syscall.LazyProc { return kernel32.NewProc(name) }

type WindowsPC struct {
	prevIdle, prevKernel, prevUser uint64
	apps                           []appDefinition
}

func platformPC() (PC, error) {
	u("SetProcessDPIAware").Call()
	pc := &WindowsPC{}
	if exe, err := os.Executable(); err == nil {
		f, err := os.Open(filepath.Join(filepath.Dir(exe), "apps.json"))
		if err == nil {
			defs, e := parseAppCatalog(f)
			f.Close()
			if e == nil {
				pc.apps = defs
				fmt.Printf("Local app catalogue: %d approved programs.\n", len(defs))
			} else {
				fmt.Println("Invalid apps.json: catalogue ignored.")
			}
		} else if !os.IsNotExist(err) {
			fmt.Println("apps.json unavailable: catalogue ignored.")
		}
	}
	return pc, nil
}
func (p *WindowsPC) Apps() []AppInfo {
	out := make([]AppInfo, 0, len(p.apps))
	for _, a := range p.apps {
		out = append(out, AppInfo{a.ID, a.Label})
	}
	return out
}
func (p *WindowsPC) launchApp(id string) error {
	for _, a := range p.apps {
		if a.ID == id {
			if !validAppPath(a.Exe) {
				break
			}
			info, err := os.Stat(a.Exe)
			if err != nil || !info.Mode().IsRegular() {
				return errors.New("Approved app not available")
			}
			cmd := exec.Command(a.Exe)
			cmd.Dir = filepath.Dir(a.Exe)
			if err = cmd.Start(); err != nil {
				return errors.New("Approved app could not start")
			}
			go cmd.Wait()
			return nil
		}
	}
	return errors.New("Approved app not available")
}
func desktopOK() bool {
	d, _, _ := u("OpenInputDesktop").Call(0, 0, 1)
	if d == 0 {
		return false
	}
	defer u("CloseDesktop").Call(d)
	var name [64]uint16
	var needed uint32
	r, _, _ := u("GetUserObjectInformationW").Call(d, 2, uintptr(unsafe.Pointer(&name[0])), uintptr(len(name)*2), uintptr(unsafe.Pointer(&needed)))
	return r != 0 && syscall.UTF16ToString(name[:]) == "Default"
}
func dimensions() (int, int) {
	w, _, _ := u("GetSystemMetrics").Call(0)
	h, _, _ := u("GetSystemMetrics").Call(1)
	return int(w), int(h)
}

type bmi struct {
	Size                   uint32
	W, H                   int32
	Planes, BitCount       uint16
	Compression, SizeImage uint32
	XPels, YPels           int32
	ClrUsed, ClrImportant  uint32
}

func (p *WindowsPC) Frame(profile ScreenProfile) ([]byte, error) {
	if !desktopOK() {
		return nil, errors.New("Desktop locked")
	}
	sw, sh := dimensions()
	if sw <= 0 || sh <= 0 || sw > 16384 || sh > 16384 {
		return nil, errors.New("Invalid screen")
	}
	w, h := fitDimensions(sw, sh, profile)
	if w < 1 || h < 1 {
		return nil, errors.New("Invalid screen")
	}
	dc, _, _ := u("GetDC").Call(0)
	if dc == 0 {
		return nil, errors.New("GetDC failed")
	}
	defer u("ReleaseDC").Call(0, dc)
	mem, _, _ := g("CreateCompatibleDC").Call(dc)
	if mem == 0 {
		return nil, errors.New("DC failed")
	}
	defer g("DeleteDC").Call(mem)
	bmp, _, _ := g("CreateCompatibleBitmap").Call(dc, uintptr(w), uintptr(h))
	if bmp == 0 {
		return nil, errors.New("Bitmap failed")
	}
	defer g("DeleteObject").Call(bmp)
	old, _, _ := g("SelectObject").Call(mem, bmp)
	if old == 0 || old == ^uintptr(0) {
		return nil, errors.New("Select failed")
	}
	g("SetStretchBltMode").Call(mem, 3)
	ok, _, _ := g("StretchBlt").Call(mem, 0, 0, uintptr(w), uintptr(h), dc, 0, 0, uintptr(sw), uintptr(sh), 0x40CC0020)
	g("SelectObject").Call(mem, old)
	if ok == 0 {
		return nil, errors.New("Capture failed")
	}
	header := bmi{Size: 40, W: int32(w), H: -int32(h), Planes: 1, BitCount: 32}
	pixels := make([]byte, w*h*4)
	result, _, _ := g("GetDIBits").Call(mem, bmp, 0, uintptr(h), uintptr(unsafe.Pointer(&pixels[0])), uintptr(unsafe.Pointer(&header)), 0)
	if result != uintptr(h) {
		return nil, errors.New("Read pixels failed")
	}
	for i := 0; i < len(pixels); i += 4 {
		pixels[i], pixels[i+2] = pixels[i+2], pixels[i]
		pixels[i+3] = 255
	}
	img := &image.RGBA{Pix: pixels, Stride: w * 4, Rect: image.Rect(0, 0, w, h)}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: profile.Quality}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

type memoryStatus struct {
	Length, Load                                                                          uint32
	TotalPhys, AvailPhys, TotalPage, AvailPage, TotalVirtual, AvailVirtual, AvailExtended uint64
}

func systemTimes() (uint64, uint64, uint64, bool) {
	var a, b, c uint64
	r, _, _ := k("GetSystemTimes").Call(uintptr(unsafe.Pointer(&a)), uintptr(unsafe.Pointer(&b)), uintptr(unsafe.Pointer(&c)))
	return a, b, c, r != 0
}
func (p *WindowsPC) Metrics() (map[string]any, error) {
	mem := memoryStatus{Length: uint32(unsafe.Sizeof(memoryStatus{}))}
	r, _, _ := k("GlobalMemoryStatusEx").Call(uintptr(unsafe.Pointer(&mem)))
	if r == 0 {
		return nil, errors.New("Memory status unavailable")
	}
	a, b, c, ok := systemTimes()
	if !ok {
		return nil, errors.New("CPU status unavailable")
	}
	if p.prevKernel == 0 {
		time.Sleep(120 * time.Millisecond)
		p.prevIdle, p.prevKernel, p.prevUser = a, b, c
		a, b, c, ok = systemTimes()
		if !ok {
			return nil, errors.New("CPU status unavailable")
		}
	}
	total := (b - p.prevKernel) + (c - p.prevUser)
	idle := a - p.prevIdle
	cpu := 0.0
	if total > 0 && idle <= total {
		cpu = 100 * float64(total-idle) / float64(total)
	}
	p.prevIdle, p.prevKernel, p.prevUser = a, b, c
	drive := os.Getenv("SystemDrive") + "\\"
	path, _ := syscall.UTF16PtrFromString(drive)
	var avail, totalDisk, free uint64
	r, _, _ = k("GetDiskFreeSpaceExW").Call(uintptr(unsafe.Pointer(path)), uintptr(unsafe.Pointer(&avail)), uintptr(unsafe.Pointer(&totalDisk)), uintptr(unsafe.Pointer(&free)))
	if r == 0 {
		return nil, errors.New("Disk status unavailable")
	}
	var batteryBuf [12]byte
	r, _, _ = k("GetSystemPowerStatus").Call(uintptr(unsafe.Pointer(&batteryBuf[0])))
	uptime, _, _ := k("GetTickCount64").Call()
	result := map[string]any{"cpu": cpu, "ramTotal": mem.TotalPhys, "ramFree": mem.AvailPhys, "diskTotal": totalDisk, "diskFree": free, "battery": -1, "ac": "unknown", "charging": false, "batterySeconds": int64(-1), "uptime": uint64(uptime) / 1000}
	if r != 0 {
		for k, v := range powerMetrics(batteryBuf) {
			result[k] = v
		}
	}
	pi := performanceInfo{Size: uint32(unsafe.Sizeof(performanceInfo{}))}
	proc := k("K32GetPerformanceInfo")
	if proc.Find() == nil {
		ok, _, _ := proc.Call(uintptr(unsafe.Pointer(&pi)), uintptr(pi.Size))
		if ok != 0 {
			if extra, valid := commitMetrics(pi); valid {
				for k, v := range extra {
					result[k] = v
				}
			}
		}
	}
	return result, nil
}
func key(v uintptr)              { u("keybd_event").Call(v, 0, 0, 0); u("keybd_event").Call(v, 0, 2, 0) }
func mouse(flags, delta uintptr) { u("mouse_event").Call(flags, 0, 0, delta, 0) }

type keyboardInput struct {
	Type, Padding         uint32
	VK, Scan              uint16
	Flags, Time, Padding2 uint32
	Extra                 uintptr
	Tail                  uint64
}

func sendKeyPlan(plan []keyStroke) error {
	if len(plan) == 0 || len(plan) > 4 {
		return errors.New("Invalid key plan")
	}
	inputs := make([]keyboardInput, len(plan))
	for i, k := range plan {
		inputs[i] = keyboardInput{Type: 1, VK: k.vk, Flags: k.flags}
	}
	size := unsafe.Sizeof(inputs[0])
	if size != 40 {
		return errors.New("Unexpected input structure")
	}
	r, _, _ := u("SendInput").Call(uintptr(len(inputs)), uintptr(unsafe.Pointer(&inputs[0])), size)
	if int(r) != len(inputs) {
		// If Windows accepted only part of the batch, release every possibly held key.
		held := remainingHeld(plan, int(r))
		release := make([]keyboardInput, len(held))
		for i, k := range held {
			release[i] = keyboardInput{Type: 1, VK: k.vk, Flags: k.flags}
		}
		if len(release) > 0 {
			u("SendInput").Call(uintptr(len(release)), uintptr(unsafe.Pointer(&release[0])), size)
		}
		return errors.New("Input denied or incomplete")
	}
	return nil
}
func sendText(s string) error {
	for _, c := range utf16.Encode([]rune(s)) {
		input := [2]keyboardInput{{Type: 1, Scan: c, Flags: 4}, {Type: 1, Scan: c, Flags: 6}}
		r, _, _ := u("SendInput").Call(2, uintptr(unsafe.Pointer(&input[0])), unsafe.Sizeof(input[0]))
		if r != 2 {
			return errors.New("Input denied by Windows")
		}
	}
	return nil
}
func systemApp(name string, args ...string) error {
	root := os.Getenv("SystemRoot")
	if root == "" {
		return errors.New("SystemRoot unavailable")
	}
	path := filepath.Join(root, "System32", name)
	if name == "explorer.exe" {
		path = filepath.Join(root, name)
	}
	cmd := exec.Command(path, args...)
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait()
	return nil
}
func (p *WindowsPC) Action(a Action) error {
	if !desktopOK() {
		return errors.New("Unlock PC locally first")
	}
	if !validAction(a) {
		return errors.New("Unsupported action")
	}
	switch a.Kind {
	case "click", "right_click", "move", "drag", "double_click":
		w, h := dimensions()
		if w <= 0 || h <= 0 {
			return errors.New("No desktop")
		}
		set := func(x, y float64) bool {
			r, _, _ := u("SetCursorPos").Call(uintptr(int(x*float64(w-1))), uintptr(int(y*float64(h-1))))
			return r != 0
		}
		if a.Kind == "drag" {
			if !set(a.StartX, a.StartY) {
				return errors.New("Cursor denied")
			}
			mouse(2, 0)
			defer mouse(4, 0)
			for i := 1; i <= 8; i++ {
				t := float64(i) / 8
				if !set(a.StartX+(a.X-a.StartX)*t, a.StartY+(a.Y-a.StartY)*t) {
					return errors.New("Cursor denied")
				}
				time.Sleep(8 * time.Millisecond)
			}
			return nil
		}
		r := uintptr(0)
		if set(a.X, a.Y) {
			r = 1
		}
		if r == 0 {
			return errors.New("Cursor denied")
		}
		if a.Kind == "click" || a.Kind == "double_click" {
			mouse(2, 0)
			mouse(4, 0)
			if a.Kind == "double_click" {
				time.Sleep(70 * time.Millisecond)
				mouse(2, 0)
				mouse(4, 0)
			}
		} else if a.Kind == "right_click" {
			mouse(8, 0)
			mouse(16, 0)
		}
	case "key", "shortcut":
		plan, ok := keyPlan(a.Kind, a.Key)
		if !ok {
			return errors.New("Invalid key")
		}
		return sendKeyPlan(plan)
	case "text":
		return sendText(a.Text)
	case "scroll_up":
		mouse(0x800, 120)
	case "scroll_down":
		mouse(0x800, uintptr(uint32(0xffffff88)))
	case "volume_down":
		key(0xAE)
	case "volume_up":
		key(0xAF)
	case "mute":
		key(0xAD)
	case "play_pause":
		key(0xB3)
	case "launch_app":
		return p.launchApp(a.Key)
	case "notepad":
		return systemApp("notepad.exe")
	case "calculator":
		return systemApp("calc.exe")
	case "explorer":
		return systemApp("explorer.exe")
	case "lock":
		r, _, _ := u("LockWorkStation").Call()
		if r == 0 {
			return errors.New("Lock failed")
		}
	case "shutdown":
		return systemApp("shutdown.exe", "/s", "/t", "0")
	case "restart":
		return systemApp("shutdown.exe", "/r", "/t", "0")
	default:
		return fmt.Errorf("unsupported action")
	}
	return nil
}

func enableVT() bool {
	h, _, _ := k("GetStdHandle").Call(uintptr(uint32(0xfffffff5)))
	var mode uint32
	ok, _, _ := k("GetConsoleMode").Call(h, uintptr(unsafe.Pointer(&mode)))
	if ok == 0 {
		return false
	}
	ok, _, _ = k("SetConsoleMode").Call(h, uintptr(mode|5))
	return ok != 0
}
