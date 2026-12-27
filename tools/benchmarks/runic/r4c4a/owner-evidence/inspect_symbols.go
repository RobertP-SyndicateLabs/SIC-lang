package main

import (
    "debug/elf"
    "fmt"
    "os"
    "strings"
)

func main() {
    f, err := elf.Open(os.Getenv("SIC_BENCH"))
    if err != nil {
        panic(err)
    }
    defer f.Close()

    fmt.Println("Architecture:", f.Machine)
    fmt.Println("Symbol table:", f.Section(".symtab") != nil)
    fmt.Println("Go PC table:", f.Section(".gopclntab") != nil)

    symbols, err := f.Symbols()
    if err != nil {
        fmt.Println("SYMBOL_READ_ERROR:", err)
        return
    }

    names := []string{
        "executePC",
        "executeR3c1",
        "executeR4c1",
        "executeR4c4",
    }

    found := 0

    for _, s := range symbols {
        for _, name := range names {
            if strings.HasSuffix(
                s.Name,
                "compiler.(*r3bPrivate)."+name,
            ) {
                fmt.Printf("%x %d T %s\n",
                    s.Value, s.Size, s.Name)
                found++
            }
        }
    }

    fmt.Println("EVALUATOR_SYMBOLS_FOUND:", found)
}
