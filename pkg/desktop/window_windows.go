//go:build windows

package desktop

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"sync"
	"syscall"
	"unsafe"
)

const (
	wsOverlappedWindow = 0x00CF0000
	wsVisible          = 0x10000000
	cwUseDefault       = uintptr(0x80000000)
	swShow             = 5
	wmSize             = 0x0005
	wmDestroy          = 0x0002
	wmAppWebViewErr    = 0x8001
	colorWindowPlus1   = 6
	coinitApartment    = 0x2
	idcArrow           = 32512
	mbOKIconError      = 0x00000010
)

var (
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	user32   = syscall.NewLazyDLL("user32.dll")
	ole32    = syscall.NewLazyDLL("ole32.dll")

	procGetModuleHandleW  = kernel32.NewProc("GetModuleHandleW")
	procCoInitializeEx    = ole32.NewProc("CoInitializeEx")
	procCoUninitialize    = ole32.NewProc("CoUninitialize")
	procRegisterClassExW  = user32.NewProc("RegisterClassExW")
	procCreateWindowExW   = user32.NewProc("CreateWindowExW")
	procShowWindow        = user32.NewProc("ShowWindow")
	procUpdateWindow      = user32.NewProc("UpdateWindow")
	procGetClientRect     = user32.NewProc("GetClientRect")
	procGetMessageW       = user32.NewProc("GetMessageW")
	procTranslateMessage  = user32.NewProc("TranslateMessage")
	procDispatchMessageW  = user32.NewProc("DispatchMessageW")
	procPostQuitMessage   = user32.NewProc("PostQuitMessage")
	procPostMessageW      = user32.NewProc("PostMessageW")
	procDefWindowProcW    = user32.NewProc("DefWindowProcW")
	procDestroyWindow     = user32.NewProc("DestroyWindow")
	procLoadIconW         = user32.NewProc("LoadIconW")
	procLoadCursorW       = user32.NewProc("LoadCursorW")
	procSetProcessDPIAwre = user32.NewProc("SetProcessDPIAware")
	procMessageBoxW       = user32.NewProc("MessageBoxW")
)

type wndClassExW struct {
	cbSize        uint32
	style         uint32
	lpfnWndProc   uintptr
	cbClsExtra    int32
	cbWndExtra    int32
	hInstance     uintptr
	hIcon         uintptr
	hCursor       uintptr
	hbrBackground uintptr
	lpszMenuName  *uint16
	lpszClassName *uint16
	hIconSm       uintptr
}

type rect struct {
	left   int32
	top    int32
	right  int32
	bottom int32
}

type point struct {
	x int32
	y int32
}

type msg struct {
	hwnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	pt      point
}

// comVtbl stores function pointers for a COM object vtable allocated in native memory.
type comVtbl [64]uintptr

// comObj mirrors a COM object's layout whose first word points to its vtable.
type comObj struct {
	vtbl *comVtbl
}

type wv2Handler struct {
	vtbl   *[4]uintptr
	invoke uintptr
}

type wv2State struct {
	mu         sync.Mutex
	hwnd       uintptr
	targetURL  string
	controller *comObj
	webview    *comObj
	initErr    error

	envHandler  *wv2Handler
	ctrlHandler *wv2Handler
}

var activeWV2 *wv2State

func openWindow(url string, opts Options) error {
	if handled, err := runNativeWebView2(url, opts); handled {
		if err != nil {
			showErrorDialog(opts.Title, err.Error())
		}
		return err
	}
	if err := runEdgeAppWindow(url, opts); err != nil {
		showErrorDialog(opts.Title, err.Error())
		return err
	}
	return nil
}

func showErrorDialog(title, text string) {
	tPtr, err1 := syscall.UTF16PtrFromString(title)
	mPtr, err2 := syscall.UTF16PtrFromString(text)
	if err1 != nil || err2 != nil {
		return
	}
	_, _, _ = procMessageBoxW.Call(0, uintptr(unsafe.Pointer(mPtr)), uintptr(unsafe.Pointer(tPtr)), mbOKIconError)
}

func loadWebView2Loader() *syscall.LazyProc {
	if exe, err := os.Executable(); err == nil {
		localDLL := filepath.Join(filepath.Dir(exe), "WebView2Loader.dll")
		if _, statErr := os.Stat(localDLL); statErr == nil {
			dll := syscall.NewLazyDLL(localDLL)
			proc := dll.NewProc("CreateCoreWebView2EnvironmentWithOptions")
			if proc.Find() == nil {
				return proc
			}
		}
	}
	loader := syscall.NewLazyDLL("WebView2Loader.dll")
	if proc := loader.NewProc("CreateCoreWebView2EnvironmentWithOptions"); proc.Find() == nil {
		return proc
	}
	return nil
}

func runNativeWebView2(url string, opts Options) (bool, error) {
	createEnvProc := loadWebView2Loader()
	if createEnvProc == nil {
		return false, nil
	}

	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	_, _, _ = procSetProcessDPIAwre.Call()
	_, _, _ = procCoInitializeEx.Call(0, coinitApartment)
	defer procCoUninitialize.Call()

	hInst, _, _ := procGetModuleHandleW.Call(0)
	hIcon, _, _ := procLoadIconW.Call(hInst, 1) // Resource ID 1 from RT_GROUP_ICON
	hCursor, _, _ := procLoadCursorW.Call(0, idcArrow)

	className, err := syscall.UTF16PtrFromString("GoVexDesktopWindow")
	if err != nil {
		return true, err
	}
	titlePtr, err := syscall.UTF16PtrFromString(opts.Title)
	if err != nil {
		return true, err
	}

	state := &wv2State{targetURL: url}
	activeWV2 = state
	defer func() {
		state.release()
		activeWV2 = nil
	}()

	wc := wndClassExW{
		cbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
		lpfnWndProc:   syscall.NewCallback(wv2WndProc),
		hInstance:     hInst,
		hIcon:         hIcon,
		hIconSm:       hIcon,
		hCursor:       hCursor,
		hbrBackground: colorWindowPlus1,
		lpszClassName: className,
	}
	atom, _, regErr := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	if atom == 0 {
		return true, fmt.Errorf("RegisterClassExW failed: %w", regErr)
	}

	hwnd, _, createErr := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(titlePtr)),
		wsOverlappedWindow|wsVisible,
		cwUseDefault, cwUseDefault,
		uintptr(opts.Width), uintptr(opts.Height),
		0, 0, hInst, 0,
	)
	if hwnd == 0 {
		return true, fmt.Errorf("CreateWindowExW failed: %w", createErr)
	}
	state.hwnd = hwnd

	_, _, _ = procShowWindow.Call(hwnd, swShow)
	_, _, _ = procUpdateWindow.Call(hwnd)

	userDataDir, err := os.MkdirTemp("", "govex-wv2-*")
	if err != nil {
		_, _, _ = procDestroyWindow.Call(hwnd)
		return true, err
	}
	defer os.RemoveAll(userDataDir)

	userDataPtr, err := syscall.UTF16PtrFromString(userDataDir)
	if err != nil {
		_, _, _ = procDestroyWindow.Call(hwnd)
		return true, err
	}

	state.envHandler = newWV2Handler(envCompletedCallback)
	state.ctrlHandler = newWV2Handler(controllerCompletedCallback)

	hr, _, _ := createEnvProc.Call(
		0,
		uintptr(unsafe.Pointer(userDataPtr)),
		0,
		uintptr(unsafe.Pointer(state.envHandler)),
	)
	if int32(hr) < 0 {
		_, _, _ = procDestroyWindow.Call(hwnd)
		return false, nil
	}

	var m msg
	for {
		ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(ret) <= 0 {
			break
		}
		_, _, _ = procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		_, _, _ = procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}

	state.mu.Lock()
	initErr := state.initErr
	state.mu.Unlock()
	if initErr != nil {
		return false, nil
	}
	return true, nil
}

func newWV2Handler(invokeFn func(this uintptr, hr uintptr, obj *comObj) uintptr) *wv2Handler {
	vtbl := &[4]uintptr{
		syscall.NewCallback(comQueryInterface),
		syscall.NewCallback(comAddRef),
		syscall.NewCallback(comRelease),
		syscall.NewCallback(invokeFn),
	}
	return &wv2Handler{vtbl: vtbl}
}

func comQueryInterface(this, riid uintptr, ppv *uintptr) uintptr {
	if ppv != nil {
		*ppv = this
	}
	return 0 // S_OK
}

func comAddRef(this uintptr) uintptr  { return 1 }
func comRelease(this uintptr) uintptr { return 1 }

func envCompletedCallback(_ uintptr, hr uintptr, env *comObj) uintptr {
	st := activeWV2
	if st == nil {
		return 0
	}
	if int32(hr) < 0 || env == nil {
		st.fail(fmt.Errorf("WebView2 environment failed (0x%08x)", uint32(hr)))
		return 0
	}
	// ICoreWebView2Environment::CreateCoreWebView2Controller (slot 3)
	res, _, _ := syscall.SyscallN(
		env.vtbl[3],
		uintptr(unsafe.Pointer(env)),
		st.hwnd,
		uintptr(unsafe.Pointer(st.ctrlHandler)),
	)
	if int32(res) < 0 {
		st.fail(fmt.Errorf("CreateCoreWebView2Controller failed (0x%08x)", uint32(res)))
	}
	return 0
}

func controllerCompletedCallback(_ uintptr, hr uintptr, controller *comObj) uintptr {
	st := activeWV2
	if st == nil {
		return 0
	}
	if int32(hr) < 0 || controller == nil {
		st.fail(fmt.Errorf("WebView2 controller failed (0x%08x)", uint32(hr)))
		return 0
	}
	// AddRef (slot 1)
	_, _, _ = syscall.SyscallN(controller.vtbl[1], uintptr(unsafe.Pointer(controller)))

	var wv *comObj
	// ICoreWebView2Controller::get_CoreWebView2 (slot 25)
	res, _, _ := syscall.SyscallN(
		controller.vtbl[25],
		uintptr(unsafe.Pointer(controller)),
		uintptr(unsafe.Pointer(&wv)),
	)
	if int32(res) < 0 || wv == nil {
		st.fail(fmt.Errorf("get_CoreWebView2 failed (0x%08x)", uint32(res)))
		return 0
	}
	_, _, _ = syscall.SyscallN(wv.vtbl[1], uintptr(unsafe.Pointer(wv)))

	st.mu.Lock()
	st.controller = controller
	st.webview = wv
	st.mu.Unlock()

	st.resizeBounds()
	// ICoreWebView2Controller::put_IsVisible (slot 4)
	_, _, _ = syscall.SyscallN(controller.vtbl[4], uintptr(unsafe.Pointer(controller)), 1)

	urlPtr, err := syscall.UTF16PtrFromString(st.targetURL)
	if err == nil {
		// ICoreWebView2::Navigate (slot 5)
		_, _, _ = syscall.SyscallN(
			wv.vtbl[5],
			uintptr(unsafe.Pointer(wv)),
			uintptr(unsafe.Pointer(urlPtr)),
		)
	}
	return 0
}

func (s *wv2State) resizeBounds() {
	s.mu.Lock()
	ctrl := s.controller
	hwnd := s.hwnd
	s.mu.Unlock()
	if ctrl == nil || hwnd == 0 {
		return
	}
	var rc rect
	_, _, _ = procGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&rc)))
	// ICoreWebView2Controller::put_Bounds (slot 6)
	if runtime.GOARCH == "arm64" {
		lo := uint64(uint32(rc.left)) | (uint64(uint32(rc.top)) << 32)
		hi := uint64(uint32(rc.right)) | (uint64(uint32(rc.bottom)) << 32)
		_, _, _ = syscall.SyscallN(ctrl.vtbl[6], uintptr(unsafe.Pointer(ctrl)), uintptr(lo), uintptr(hi))
		return
	}
	_, _, _ = syscall.SyscallN(ctrl.vtbl[6], uintptr(unsafe.Pointer(ctrl)), uintptr(unsafe.Pointer(&rc)))
}

func (s *wv2State) fail(err error) {
	s.mu.Lock()
	s.initErr = err
	hwnd := s.hwnd
	s.mu.Unlock()
	if hwnd != 0 {
		_, _, _ = procPostMessageW.Call(hwnd, wmAppWebViewErr, 0, 0)
	}
}

func (s *wv2State) release() {
	s.mu.Lock()
	wv := s.webview
	ctrl := s.controller
	s.webview = nil
	s.controller = nil
	s.mu.Unlock()
	if wv != nil {
		_, _, _ = syscall.SyscallN(wv.vtbl[2], uintptr(unsafe.Pointer(wv)))
	}
	if ctrl != nil {
		// ICoreWebView2Controller::Close (slot 24) then Release (slot 2)
		_, _, _ = syscall.SyscallN(ctrl.vtbl[24], uintptr(unsafe.Pointer(ctrl)))
		_, _, _ = syscall.SyscallN(ctrl.vtbl[2], uintptr(unsafe.Pointer(ctrl)))
	}
}

func wv2WndProc(hwnd uintptr, message uint32, wParam, lParam uintptr) uintptr {
	switch message {
	case wmSize:
		if activeWV2 != nil {
			activeWV2.resizeBounds()
		}
		return 0
	case wmAppWebViewErr:
		_, _, _ = procDestroyWindow.Call(hwnd)
		return 0
	case wmDestroy:
		_, _, _ = procPostQuitMessage.Call(0)
		return 0
	default:
		ret, _, _ := procDefWindowProcW.Call(hwnd, uintptr(message), wParam, lParam)
		return ret
	}
}

func runEdgeAppWindow(url string, opts Options) error {
	bin := findWindowsAppBrowser()
	if bin == "" {
		return errors.New("neither WebView2Loader.dll nor Microsoft Edge / Chrome was found; install Microsoft Edge WebView2 Runtime")
	}

	profileDir, err := os.MkdirTemp("", "govex-desktop-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(profileDir)

	args := []string{
		"--app=" + url,
		"--new-window",
		"--user-data-dir=" + profileDir,
		"--window-size=" + strconv.Itoa(opts.Width) + "," + strconv.Itoa(opts.Height),
		"--no-first-run",
		"--no-default-browser-check",
	}
	return exec.Command(bin, args...).Run()
}

func findWindowsAppBrowser() string {
	candidates := []string{
		filepath.Join(os.Getenv("ProgramFiles(x86)"), "Microsoft", "Edge", "Application", "msedge.exe"),
		filepath.Join(os.Getenv("ProgramFiles"), "Microsoft", "Edge", "Application", "msedge.exe"),
		filepath.Join(os.Getenv("LocalAppData"), "Microsoft", "Edge", "Application", "msedge.exe"),
		filepath.Join(os.Getenv("ProgramFiles"), "Google", "Chrome", "Application", "chrome.exe"),
		filepath.Join(os.Getenv("ProgramFiles(x86)"), "Google", "Chrome", "Application", "chrome.exe"),
	}
	for _, p := range candidates {
		if p != "" {
			if info, err := os.Stat(p); err == nil && !info.IsDir() {
				return p
			}
		}
	}
	for _, name := range []string{"msedge.exe", "chrome.exe"} {
		if p, err := exec.LookPath(name); err == nil {
			return p
		}
	}
	return ""
}
