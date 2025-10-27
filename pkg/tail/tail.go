package tail

import (
    "bufio"
    "flag"
    "fmt"
    "io"
    "os"
)

// tail prints the last n lines of the provided files (or stdin if none).
// It accepts args in the form: [-n N] [file...]
func Tail(args []string) {
    fs := flag.NewFlagSet("tail", flag.ContinueOnError)
    n := fs.Int("n", 10, "number of lines to print")
    fs.SetOutput(io.Discard)
    if err := fs.Parse(args); err != nil {
        fmt.Fprintln(os.Stderr, "usage: tail [-n N] [file...]")
        os.Exit(2)
    }

    if *n < 0 {
        fmt.Fprintln(os.Stderr, "invalid count: must be non-negative")
        os.Exit(2)
    }

    files := fs.Args()
    if len(files) == 0 {
        if err := printLastN(os.Stdin, *n); err != nil {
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
        if err := printLastN(f, *n); err != nil {
            fmt.Fprintf(os.Stderr, "error reading %s: %v\n", filename, err)
        }
        f.Close()
    }
}

func printLastN(r io.Reader, n int) error {
    if n == 0 {
        return nil
    }

    scanner := bufio.NewScanner(r)
    var lines []string

    for scanner.Scan() {
        lines = append(lines, scanner.Text())
    }

    if err := scanner.Err(); err != nil {
        return err
    }

    total := len(lines)
    if n > total {
        n = total
    }

    for _, line := range lines[total-n:] {
        fmt.Println(line)
    }

    return nil
}
