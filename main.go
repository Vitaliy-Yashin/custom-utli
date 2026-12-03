package main

import (
	"fmt"
	"os"
)

var db_file = os.Getenv("CONFIG_PATH")

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: util <add|get|delete|list> [flags]")
		os.Exit(1)
	}
	switch os.Args[1] {
	case "add":
		cmdAdd(os.Args[2])
	case "get":
		cmdGet(os.Args[2])
	case "delete":
		cmdDelete(os.Args[2])
	case "list":
		cmdList()
	default:
		fmt.Fprintln(os.Stderr, "unknown command:", os.Args[1])
		os.Exit(1)
	}
}
