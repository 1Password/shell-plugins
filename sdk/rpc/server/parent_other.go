//go:build !unix

package server

// ExitWhenParentExits does nothing on this platform: a process is not re-parented when its parent exits, so its
// parent pid does not tell whether the parent is still running.
func ExitWhenParentExits() {}
