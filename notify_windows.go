//go:build windows

package main

import (
	"fmt"
	"os"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"

	"github.com/three-ball/agentchi/internal/focus"
)

// Windows shows Mochi's own bubbles only. AGENTCHI_NOTIFY=1 also sends native Windows toasts.
var (
	nativeToasts = os.Getenv("AGENTCHI_NOTIFY") == "1"
	toasts       = notifications.New()
)

// sendNotify sends a Windows toast when asked for, through the Wails notifications service.
func sendNotify(title, body string) error {
	if !nativeToasts {
		return nil
	}
	return toasts.SendNotification(notifications.NotificationOptions{
		ID: fmt.Sprint(time.Now().UnixNano()), Title: title, Body: body,
	})
}

func platformServices() []application.Service {
	if !nativeToasts { // the service registers the app with Windows on start; skip that when unused
		return nil
	}
	return []application.Service{application.NewService(toasts)}
}

// sessionTitles names sessions by their Claude Desktop chat title.
func sessionTitles() func(string) string { return focus.Titles() }
