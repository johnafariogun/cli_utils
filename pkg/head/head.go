package head

import (
    "bufio"
    "flag"
    "fmt"
    "io"
    "os"
)

// Head prints the first n lines of the provided files (or stdin if none).
// It accepts args in the form: [-n N] [file...]
func Head(args []string) {
    fs := flag.NewFlagSet("head", flag.ContinueOnError)
    n := fs.Int("n", 10, "number of lines to print")

    fs.SetOutput(io.Discard)
    if err := fs.Parse(args); err != nil {
        fmt.Fprintln(os.Stderr, "usage: head [-n N] [file...]")
        os.Exit(2)
    }

    if *n < 0 {
        fmt.Fprintln(os.Stderr, "invalid count: must be non-negative")
        os.Exit(2)
    }

    files := fs.Args()
    if len(files) == 0 {
        if err := printFirstN(os.Stdin, *n); err != nil {
            fmt.Fprintf(os.Stderr, "error reading stdin: %v\n", err)
            os.Exit(1)
        }
        return
    }

    multiple := len(files) > 1
    for i, filename := range files {
        if multiple {
            if i > 0 {
                fmt.Println()
            }
            fmt.Printf("==> %s <==\n", filename)
        }
        f, err := os.Open(filename)
        if err != nil {
            fmt.Fprintf(os.Stderr, "error opening %s: %v\n", filename, err)
            continue
        }
        if err := printFirstN(f, *n); err != nil {
            fmt.Fprintf(os.Stderr, "error reading %s: %v\n", filename, err)
        }
        f.Close()
    }
}

func printFirstN(r io.Reader, n int) error {
    if n == 0 {
        return nil
    }
    scanner := bufio.NewScanner(r)
    count := 0
    for scanner.Scan() {
        fmt.Println(scanner.Text())
        count++
        if count >= n {
            break
        }
    }
    return scanner.Err()
}
