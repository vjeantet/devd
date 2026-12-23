//go:build !windows

package main

import "github.com/toqueteos/webbrowser"

func openBrowserURL(target string) error {
	return webbrowser.Open(target)
}
