package main

import (
	"flag"
	"github.com/speedyhoon/todolist"
)

func main() {
	// Command line flags.
	host := flag.String("host", "localhost", "host to listen on")
	port := flag.Uint64("port", 6565, "HTTP port to listen on")
	openBrowser := flag.Bool("b", false, "open browser at startup")
	flag.Parse()

	todolist.NewServer(*host, uint16(*port), *openBrowser).Run()
}
