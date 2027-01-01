//go:build unix

package server

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWatchParent(t *testing.T) {
	t.Run("calls onExit once the parent pid changes", func(t *testing.T) {
		ppids := []int{4242, 4242, 1}
		calls := 0
		getppid := func() int {
			ppid := ppids[calls]
			calls++
			return ppid
		}
		exited := false

		watchParent(4242, getppid, time.Millisecond, func() { exited = true })

		assert.True(t, exited)
		assert.Equal(t, len(ppids), calls)
	})

	t.Run("returns right away if the parent is init", func(t *testing.T) {
		getppid := func() int {
			t.Error("getppid should not be called")
			return 1
		}

		watchParent(1, getppid, time.Millisecond, func() { t.Error("onExit should not be called") })
	})
}

// parentWatchHelperEnv tells the test binary which process of TestExitWhenParentExits to run as.
const parentWatchHelperEnv = "SHELL_PLUGINS_PARENT_WATCH_HELPER"

// TestExitWhenParentExits runs the test binary as a parent process, which runs it again as a child process that
// watches its parent the way a plugin does. Once the parent is killed, the child should exit on its own.
func TestExitWhenParentExits(t *testing.T) {
	r, w, err := os.Pipe()
	require.NoError(t, err)
	defer func() { _ = r.Close() }()

	parent := exec.Command(os.Args[0], "-test.run=^TestParentWatchHelper$")
	parent.Env = append(os.Environ(), parentWatchHelperEnv+"=parent")
	parent.Stdout = w
	parent.Stderr = os.Stderr
	require.NoError(t, parent.Start())
	require.NoError(t, w.Close())

	lines := bufio.NewScanner(r)
	require.True(t, lines.Scan(), "the child process did not start")
	var childPid int
	_, err = fmt.Sscanf(lines.Text(), "child %d", &childPid)
	require.NoError(t, err)

	require.NoError(t, parent.Process.Kill())
	_ = parent.Wait()

	// The child holds the last write end of the pipe, so reading reaches EOF once the child has exited.
	rest := make(chan []string, 1)
	go func() {
		var out []string
		for lines.Scan() {
			out = append(out, lines.Text())
		}
		rest <- out
	}()
	select {
	case out := <-rest:
		assert.Equal(t, []string{"parent exited"}, out)
	case <-time.After(10 * time.Second):
		_ = syscall.Kill(childPid, syscall.SIGKILL)
		t.Fatal("the child process kept running after its parent was killed")
	}
}

// TestParentWatchHelper is not a real test: it runs one of the processes of TestExitWhenParentExits, and does nothing
// otherwise.
func TestParentWatchHelper(t *testing.T) {
	switch os.Getenv(parentWatchHelperEnv) {
	case "parent":
		child := exec.Command(os.Args[0], "-test.run=^TestParentWatchHelper$")
		child.Env = append(os.Environ(), parentWatchHelperEnv+"=child")
		child.Stdout = os.Stdout
		child.Stderr = os.Stderr
		if err := child.Start(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		time.Sleep(time.Minute) // until TestExitWhenParentExits kills this process
		os.Exit(3)
	case "child":
		go watchParent(os.Getppid(), os.Getppid, 10*time.Millisecond, func() {
			fmt.Println("parent exited")
			os.Exit(0)
		})
		fmt.Printf("child %d\n", os.Getpid())
		time.Sleep(time.Minute) // until watchParent exits this process
		os.Exit(3)
	}
}
