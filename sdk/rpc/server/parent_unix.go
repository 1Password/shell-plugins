//go:build unix

package server

import (
	"os"
	"time"
)

// parentPollInterval is how often ExitWhenParentExits checks whether the parent process is still running.
const parentPollInterval = time.Second

// ExitWhenParentExits exits the current process shortly after its parent process exits.
//
// The op CLI runs a local plugin as a child process in a session of its own, and stops it once it no longer needs it.
// If op gets killed before that (for example by SIGTERM or SIGHUP, as happens when a command times out or its
// terminal goes away), nothing stops the plugin: go-plugin's server ignores SIGINT, keeps listening after op's
// connection has closed and never exits on its own, so each such run would leave a plugin process behind.
//
// On Unix, a process whose parent exits is re-parented to init (launchd on macOS) or a subreaper, so its parent pid
// changes. ExitWhenParentExits watches for that change in the background.
func ExitWhenParentExits() {
	go watchParent(os.Getppid(), os.Getppid, parentPollInterval, func() { os.Exit(0) })
}

// watchParent calls getppid every interval, and once it returns anything other than ppid, calls onExit and returns.
// It returns right away if ppid is 1 or lower: the parent is then init itself, or the original parent has already
// exited, and there is no change left to wait for.
func watchParent(ppid int, getppid func() int, interval time.Duration, onExit func()) {
	if ppid <= 1 {
		return
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for range ticker.C {
		if getppid() != ppid {
			onExit()
			return
		}
	}
}
