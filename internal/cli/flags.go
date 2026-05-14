package cli

import (
	"flag"
	"fmt"
	"time"
)

func ParseArgs(args []string) (Config, error) {
	fs := flag.NewFlagSet("dripline", flag.ContinueOnError)

	var cfg Config

	fs.StringVar(&cfg.output, "o", ".", "output directory")
	fs.IntVar(&cfg.retries, "r", 3, "retry count")
	timeoutSeconds := fs.Int("timeout", 30, "timeout in seconds")

	if err := fs.Parse(args); err != nil {
		return cfg, err
	}

	cfg.timeout = time.Duration(*timeoutSeconds) * time.Second

	rest := fs.Args()
	if len(rest) == 0 {
		return cfg, fmt.Errorf("expected at least one URL")
	}

	cfg.urls = rest

	return cfg, nil
}
