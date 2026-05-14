package main

import (
	"fmt"
	"os"
	"sync"

	"github.com/nagipo/dripline/internal/cli"
	"github.com/nagipo/dripline/internal/downloader"
)

func main() {
	fmt.Println("ready")

	cfg, err := cli.ParseArgs(os.Args[1:])
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("start download from:")
	for _, url := range cfg.GetUrls() {
		fmt.Println(url)
	}

	d := downloader.New(downloader.NewConfig(cfg.GetOutput(), cfg.GetTimeout()))
	var wg sync.WaitGroup

	for _, rawURL := range cfg.GetUrls() {
		wg.Add(1)
		go func(url string) {
			defer wg.Done()
			if err := d.Download(rawURL); err != nil {
				fmt.Fprintln(os.Stderr, "download failed:", url, err)
				return
			}
			fmt.Println("downloaded:", url)
		}(rawURL)
	}

	wg.Wait()
	fmt.Println("done")
}
