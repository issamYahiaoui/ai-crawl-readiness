// Command crawl-ready checks whether AI crawlers and answer engines can read a page.
package main

import (
	"context"
	"os"
	"os/signal"

	"github.com/issamYahiaoui/ai-crawl-readiness/internal/cli"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	code := cli.Run(ctx, os.Args[1:], cli.Env{Stdout: os.Stdout, Stderr: os.Stderr, Color: isTerminal(os.Stdout) && os.Getenv("NO_COLOR") == ""})
	stop()
	os.Exit(code)
}

func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}
