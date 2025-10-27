package ls

import (
    "flag"
    "fmt"
    "io"
    "os"
    "path/filepath"
    "sort"
)

// LS lists directory contents. Supports: ls [-l] [path...]
// -l shows a simple long listing (mode and size).
func LS(args []string) {
    fs := flag.NewFlagSet("ls", flag.ContinueOnError)
    long := fs.Bool("l", false, "long listing")
    fs.SetOutput(io.Discard)
    if err := fs.Parse(args); err != nil {
        fmt.Fprintln(os.Stderr, "usage: ls [-l] [path...]")
        os.Exit(2)
    }

    paths := fs.Args()
    if len(paths) == 0 {
        paths = []string{"."}
    }

    multiple := len(paths) > 1
    for i, p := range paths {
        if multiple {
            if i > 0 {
                fmt.Println()
            }
            fmt.Printf("%s:\n", p)
        }

        info, err := os.Stat(p)
        if err != nil {
            fmt.Fprintf(os.Stderr, "ls: %s: %v\n", p, err)
            continue
        }

        if !info.IsDir() {
            // single file
            if *long {
                fmt.Printf("%s %12d %s\n", info.Mode().String(), info.Size(), p)
            } else {
                fmt.Println(p)
            }
            continue
        }

        entries, err := os.ReadDir(p)
        if err != nil {
            fmt.Fprintf(os.Stderr, "ls: %s: %v\n", p, err)
            continue
        }
        names := make([]string, 0, len(entries))
        for _, e := range entries {
            names = append(names, e.Name())
        }
        sort.Strings(names)
        for _, name := range names {
            if *long {
                fi, err := os.Stat(filepath.Join(p, name))
                if err != nil {
                    fmt.Println(name)
                    continue
                }
                fmt.Printf("%s %12d %s\n", fi.Mode().String(), fi.Size(), name)
            } else {
                fmt.Println(name)
            }
        }
    }
}
