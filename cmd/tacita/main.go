// Command tacita is the local voice dictation daemon and its control CLI.
package main

import (
	"fmt"
	"os"
	"runtime"

	"gitlab.com/integral-inference/tacita/internal/paths"
)

// AppKit, GTK and Win32 windows must run on the process's main thread.
func init() { runtime.LockOSThread() }

const usage = `usage: tacita <command> [options]

Commands:
  start                 start the background app (default)
  run                   run the daemon in the foreground
  stop                  quit the running daemon
  status                print daemon state
  settings              open Settings
  recover               copy the latest saved transcript to the clipboard
  models install|verify [--multilingual] [--meeting]
                        download or check offline model weights
  ctl [--print] <command>
                        send start|stop|push|dictate|raw|meeting|collaborative|
                        ptt|ptt-stop|cancel|toggle|paste-last|reload to the
                        daemon; --print writes the transcript of the session
                        the command finishes to stdout instead of pasting it
  shortcuts apply|remove
                        register GNOME shortcuts (Linux)
  mcp [--history PATH] [--meetings PATH]
                        run read-only local MCP server over stdio (BM25 search)
  render-overlay        render overlay states to PNG files (diagnostics)
  version               print version information
`

func main() {
	args := os.Args[1:]
	if err := paths.MigrateLegacy(); err != nil {
		fmt.Fprintf(os.Stderr, "tacita: could not move files from the old Dictatr location: %v\n", err)
	}
	// The system (Finder, a login item, the Start menu) starts the app
	// without a command: run the app itself.
	cmd := "start"
	if launchedAsApp(args) {
		cmd, args = "run", nil
	}
	if len(args) > 0 {
		cmd, args = args[0], args[1:]
	}
	var err error
	switch cmd {
	case "start":
		err = cmdStart(args)
	case "run", "live":
		err = cmdRun(args)
	case "stop":
		err = cmdStop(args)
	case "status":
		err = cmdStatus(args)
	case "settings":
		err = cmdSettings(args)
	case "recover":
		err = cmdRecover(args)
	case "models":
		err = cmdModels(args)
	case "ctl":
		err = cmdCtl(args)
	case "shortcuts", "hotkey":
		err = cmdShortcuts(args)
	case "mcp":
		err = cmdMCP(args)
	case "render-overlay":
		err = cmdRenderOverlay(args)
	case "version", "--version", "-v":
		err = cmdVersion(args)
	case "help", "-h", "--help":
		fmt.Print(usage)
		return
	default:
		fmt.Fprintf(os.Stderr, "tacita: unknown command %q\n\n%s", cmd, usage)
		os.Exit(2)
	}
	if err != nil {
		if code, ok := err.(exitCode); ok {
			os.Exit(int(code))
		}
		fmt.Fprintf(os.Stderr, "tacita %s: %v\n", cmd, err)
		os.Exit(1)
	}
}

// exitCode ends the process with a status without printing an error.
type exitCode int

func (e exitCode) Error() string { return fmt.Sprintf("exit status %d", int(e)) }
