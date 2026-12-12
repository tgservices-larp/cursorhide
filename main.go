//go:build windows

package main

import (
	"runtime"
	"syscall"
	"unsafe"
)

var (
	user32 = syscall.NewLazyDLL("user32.dll")
	k32    = syscall.NewLazyDLL("kernel32.dll")

	pSetHook   = user32.NewProc("SetWindowsHookExW")
	pCallNext  = user32.NewProc("CallNextHookEx")
	pGetMsg    = user32.NewProc("GetMessageW")
	pCreateCur = user32.NewProc("CreateCursor")
	pSetSysCur = user32.NewProc("SetSystemCursor")
	pSysParams = user32.NewProc("SystemParametersInfoW")
	pKeyState  = user32.NewProc("GetAsyncKeyState")
	pPostQuit  = user32.NewProc("PostQuitMessage")
	pModule    = k32.NewProc("GetModuleHandleW")
)

const (
	whKeyboardLL = 13
	wmKeyDown    = 0x0100
	vkNext       = 0x22 // Page Down
	vkShift      = 0x10
	spiSetCursors = 0x0057
)

var cursorIDs = []uintptr{32512, 32513, 32514, 32515, 32516, 32640, 32641, 32642, 32643, 32644, 32645, 32646, 32648, 32649, 32650, 32651}

var hidden bool

func hide() {
	// 32x32 fully transparent cursor: AND mask all 1s, XOR mask all 0s.
	and := make([]byte, 128)
	for i := range and {
		and[i] = 0xFF
	}
	xor := make([]byte, 128)
	hmod, _, _ := pModule.Call(0)
	for _, id := range cursorIDs {
		// SetSystemCursor takes ownership of the handle, so make one per id.
		h, _, _ := pCreateCur.Call(hmod, 0, 0, 32, 32,
			uintptr(unsafe.Pointer(&and[0])), uintptr(unsafe.Pointer(&xor[0])))
		if h != 0 {
			pSetSysCur.Call(h, id)
		}
	}
	hidden = true
}

func show() {
	pSysParams.Call(spiSetCursors, 0, 0, 0)
	hidden = false
}

type kbd struct {
	vk, scan, flags, time uint32
	extra                 uintptr
}

func hook(code int, wparam, lparam uintptr) uintptr {
	if code >= 0 && wparam == wmKeyDown {
		k := (*kbd)(unsafe.Pointer(lparam))
		if k.vk == vkNext {
			if s, _, _ := pKeyState.Call(vkShift); s&0x8000 != 0 {
				// Shift+PageDown: restore cursor and quit.
				show()
				pPostQuit.Call(0)
			} else if hidden {
				show()
			} else {
				hide()
			}
		}
	}
	r, _, _ := pCallNext.Call(0, uintptr(code), wparam, lparam)
	return r
}

func main() {
	runtime.LockOSThread()
	defer show()
	cb := syscall.NewCallback(hook)
	hmod, _, _ := pModule.Call(0)
	pSetHook.Call(whKeyboardLL, cb, hmod, 0)
	var msg [48]byte
	for {
		r, _, _ := pGetMsg.Call(uintptr(unsafe.Pointer(&msg[0])), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
	}
}
