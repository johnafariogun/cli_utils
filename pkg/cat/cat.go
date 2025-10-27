package cat

import (
    "fmt"
    "os"
)

// Cat function simulates the behavior of the Unix cat command
func Cat(args []string) {
    if len(args) == 0 {
        fmt.Fprintln(os.Stderr, "usage: cat <file1> <file2> ...")
        os.Exit(2)
    }
    for _, file := range args {
        f, err := os.Open(file)
        if err != nil {
            fmt.Fprintf(os.Stderr, "error opening file %s: %v\n", file, err)
            continue
        }
        // ensure file is closed for each iteration
        func() {
            defer f.Close()
            content, err := os.ReadFile(file)
            if err != nil {
                fmt.Fprintf(os.Stderr, "error reading file %s: %v\n", file, err)
                return
            }
            fmt.Print(string(content))
        }()
		println("\n")
    }
    // keep the informational print removed or minimal; the function should behave like cat
}
