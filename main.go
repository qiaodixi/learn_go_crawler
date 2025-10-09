package main

import (
	"fmt"
	"log/slog"
	"os"
)

func main() {
	argsWithProg := os.Args[1:]
	argLen := len(argsWithProg)
	slog.Info("Dixi#debug", "args", argsWithProg, "len", argLen)

	if argLen < 1 {
		fmt.Println("no website provided")
		os.Exit(1)
	} else if argLen > 1 {
		fmt.Println("too many arguments provided")
		os.Exit(1)
	} else {
		fmt.Printf("starting crawl\n%s", argsWithProg[0])
	}
}
