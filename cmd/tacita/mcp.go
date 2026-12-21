package main

import (
	"flag"
	"os"

	"gitlab.com/integral-inference/tacita/internal/config"
	"gitlab.com/integral-inference/tacita/internal/mcp"
	"gitlab.com/integral-inference/tacita/internal/paths"
	"gitlab.com/integral-inference/tacita/internal/version"
)

func cmdMCP(args []string) error {
	fs := flag.NewFlagSet("mcp", flag.ContinueOnError)
	hist := fs.String("history", "", "path to history.jsonl (defaults to config/data dir)")
	meetings := fs.String("meetings", "", "path to meetings directory (defaults to data dir)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	cfg, err := config.Load("")
	if err != nil {
		cfg = config.Default()
	}
	histPath := *hist
	if histPath == "" {
		histPath = cfg.HistoryPath()
	}
	meetingsDir := *meetings
	if meetingsDir == "" {
		meetingsDir = paths.MeetingsDir()
	}
	srv := &mcp.Server{
		HistoryPath: histPath,
		MeetingsDir: meetingsDir,
		Version:     version.Version,
	}
	return srv.Serve(os.Stdin, os.Stdout)
}
