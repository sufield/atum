package main

import (
    "project/internal/adapters/filesystem"
    "project/internal/adapters/input"
    "project/internal/adapters/output"
    "project/internal/domain"
)

func main() {
    cliProvider := input.NewCLIPathProvider()
    consolePrinter := &output.ConsolePrinter{}
    osResolver := filesystem.NewOSPathResolver()
    osWalker := filesystem.NewOSWalker()

    service := domain.NewDirectoryService(cliProvider, osResolver, osWalker, consolePrinter)
    _ = service.Run() // Ignore error to match original behavior
}
