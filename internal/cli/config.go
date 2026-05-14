package cli

import "time"

type Config struct {
	urls    []string
	output  string
	retries int
	timeout time.Duration
}

func NewConfig(urls []string, output string, retries int, timeout time.Duration) Config {
	return Config{
		urls:    urls,
		output:  output,
		retries: retries,
		timeout: timeout,
	}
}

func (c Config) GetUrls() []string {
	return c.urls
}

func (c Config) GetOutput() string {
	return c.output
}

func (c Config) GetRetries() int {
	return c.retries
}

func (c Config) GetTimeout() time.Duration {
	return c.timeout
}
