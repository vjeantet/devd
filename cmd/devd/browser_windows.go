package main

import (
	"fmt"
	"runtime"
	"syscall"

	"golang.org/x/sys/windows"
)

func openBrowserURL(target string) error {
	address, err := windows.UTF16PtrFromString(target)
	if err != nil {
		return err
	}

	// Pass the URL to the default handler without parsing it as a command line.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	err = windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED|windows.COINIT_DISABLE_OLE1DDE)
	if err != nil && err != syscall.Errno(windows.S_FALSE) {
		return fmt.Errorf("initialize COM: %w", err)
	}
	defer windows.CoUninitialize()

	return windows.ShellExecute(0, nil, address, nil, nil, windows.SW_SHOWNORMAL)
}
