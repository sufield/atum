package main

import (
    "project/internal/adapters/input"
    "project/internal/adapters/io"
    "project/internal/adapters/output"
    "project/internal/domain"
)

func main() {
    cliProvider := input.NewCLIPathProvider()
    factory := io.NewOSReaderFactory()
    consolePrinter := &output.ConsolePrinter{}

    service := domain.NewFileService(cliProvider, factory, consolePrinter)
    _ = service.Process() // Ignore error to match original behavior
}
