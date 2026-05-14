package downloader

import "time"

type Config struct {
	output  string
	timeout time.Duration
}

func NewConfig(output string, timeout time.Duration) Config {
	return Config{
		output:  output,
		timeout: timeout,
	}
}

func (c Config) GetOutput() string {
	return c.output
}

func (c Config) GetTimeout() time.Duration {
	return c.timeout
}
