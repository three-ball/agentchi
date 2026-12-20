//go:build windows

package main

import (
	"fmt"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"
)

var toasts = notifications.New()

// sendNotify shows a Windows toast through the Wails notifications service (verified on Windows 11 in phase 0).
func sendNotify(title, body string) error {
	return toasts.SendNotification(notifications.NotificationOptions{
		ID: fmt.Sprint(time.Now().UnixNano()), Title: title, Body: body,
	})
}

func platformServices() []application.Service {
	return []application.Service{application.NewService(toasts)}
}
