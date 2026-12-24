//go:build !windows

package main

import (
	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/three-ball/agentchi/internal/notify"
)

// sendNotify shows a desktop notification: notify-send on Linux.
var sendNotify = notify.NotifySend

func platformServices() []application.Service { return nil }

// sessionTitles keeps the folder names here: the dock's rows are unchanged outside Windows.
func sessionTitles() func(string) string { return nil }

// shortPath only matters on Windows.
func shortPath(dir string) string { return dir }
