package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/mekhushi/platypusx/internal/proxy"
	"github.com/mekhushi/platypusx/internal/utils"
)

var (
	version = "1.0.0"
)

func main() {
	port := flag.Int("port", 8080, "Port to run the proxy on")
	cacheSize := flag.Int("cache-size", 100, "Maximum number of cached entries")
	verbose := flag.Bool("verbose", false, "Enable verbose sarcastic logging")
	showVersion := flag.Bool("version", false, "Show version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Printf("PlatypusX v%s\n", version)
		return
	}

	utils.PrintBanner()

	logger := utils.NewLogger(*verbose, log.New(os.Stdout, "[PlatypusX] ", log.LstdFlags))
	logger.Log("Starting PlatypusX on port %d with cache size %d", *port, *cacheSize)

	p := proxy.NewProxy(*cacheSize, *verbose, logger)
	if err := p.Start(*port); err != nil {
		fmt.Println("Angry Platypus says: couldn't start server:", err)
		os.Exit(1)
	}
}
