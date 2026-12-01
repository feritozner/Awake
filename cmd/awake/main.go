//go:build windows

package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"awake/internal/spinner"
	"awake/internal/tray"
	"awake/internal/winapi"
)

func main() {
	mutexHandle, ok := winapi.AcquireSingleInstance()
	if !ok {
		return
	}
	defer winapi.CloseHandle(mutexHandle)

	winapi.EnableDPIAwareness()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sp := spinner.New()
	trayApp := tray.New(sp, cancel)

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sigCh)
	go func() {
		select {
		case <-sigCh:
			cancel()
			trayApp.RequestQuit()
		case <-ctx.Done():
		}
	}()

	go sp.Run(ctx)

	_ = trayApp.Run()
}
