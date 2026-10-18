package main

// launchedAsApp is false: desktop launchers run `dictatr start`.
func launchedAsApp([]string) bool { return false }

// logToFile is a no-op: `dictatr start` already sends a background run's
// output to the log file, and systemd sends it to the journal.
func logToFile() {}
