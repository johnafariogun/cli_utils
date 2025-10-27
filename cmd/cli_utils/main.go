package main

import (
    "fmt"
    "os"
    "cli_utils/pkg/cat"
    "cli_utils/pkg/head"
    "cli_utils/pkg/ls"
    "cli_utils/pkg/tail"
)

func main() {
    if len(os.Args) < 2 {
        fmt.Fprintln(os.Stderr, "usage: cli_utils <cat|ls|head|tail> [args]")
        os.Exit(2)
    }
    cmd := os.Args[1]
    switch cmd {
    case "cat":
        println("Executing cat command")
        cat.Cat(os.Args[2:])
    case "ls":
        println("Executing ls command")
        ls.LS(os.Args[2:])
    case "head":
        println("Executing head command")
        head.Head(os.Args[2:])
    case "tail":
		println("Executing tail command")
        tail.Tail(os.Args[2:])
	default:
        fmt.Fprintf(os.Stderr, "unknown subcommand: %s\n", cmd)
        os.Exit(2)
    }
}