package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	_ = flag.String("addr", "127.0.0.1:8080", "HTTP listen address")
	_ = flag.String("data", "tasks.json", "task snapshot path")
	flag.Parse()

	fmt.Fprintln(os.Stderr, "command startup not implemented")
	os.Exit(1)
}
