```bash
mkdir -p project/internal/domain
mkdir -p project/internal/ports/input
mkdir -p project/internal/ports/output
mkdir -p project/internal/ports/rpc
mkdir -p project/internal/adapters/input
mkdir -p project/internal/adapters/output
mkdir -p project/internal/adapters/rpc
```
```
project/
├── go.mod
├── main_client.go
├── main_server.go
└── internal/
    ├── domain/
    │   └── reading_list.go
    ├── ports/
    │   ├── input/
    │   │   └── address_provider.go
    │   ├── output/
    │   │   └── logger.go
    │   └── rpc/
    │       ├── client.go
    │       └── service.go
    └── adapters/
        ├── input/
        │   └── cli_address_provider.go
        ├── output/
        │   └── log_adapter.go
        └── rpc/
            ├── http_client.go
            └── http_server.go
```

**internal/domain/reading_list.go**
```go
package domain

import (
    "errors"
    "fmt"
    "strings"
)

// Errors
var (
    ErrISBN     = errors.New("missing ISBN")
    ErrDuplicate = errors.New("duplicate book")
    ErrMissing  = errors.New("missing book")
)

// Book represents a book entry.
type Book struct {
    ISBN   string
    Title  string
    Author string
    Year   int
    Pages  int
}

func (b Book) String() string {
    var sb strings.Builder
    fmt.Fprintf(&sb, "%s - %s", b.Title, b.Author)
    if b.Year != 0 {
        fmt.Fprintf(&sb, " (%d)", b.Year)
    }
    if b.Pages != 0 {
        fmt.Fprintf(&sb, " %d pages", b.Pages)
    }
    return sb.String()
}

// Progress represents progress for a book.
type Progress struct {
    ISBN  string
    Pages int
}

// ReadingService is the domain port for reading list operations.
type ReadingService interface {
    AddBook(b Book) error
    RemoveBook(isbn string) error
    GetProgress(isbn string) (int, error)
    SetProgress(p Progress) error
    AdvanceProgress(p Progress) error
}

// ReadingList is the core domain entity implementing ReadingService.
type ReadingList struct {
    Books    []Book
    Progress []int
}

func (r *ReadingList) bookIndex(isbn string) int {
    for i := range r.Books {
        if isbn == r.Books[i].ISBN {
            return i
        }
    }
    return -1
}

func (r *ReadingList) AddBook(b Book) error {
    if b.ISBN == "" {
        return ErrISBN
    }
    if r.bookIndex(b.ISBN) != -1 {
        return ErrDuplicate
    }
    r.Books = append(r.Books, b)
    r.Progress = append(r.Progress, 0)
    return nil
}

func (r *ReadingList) RemoveBook(isbn string) error {
    if isbn == "" {
        return ErrISBN
    }
    i := r.bookIndex(isbn)
    if i == -1 {
        return ErrMissing
    }
    // Replace with last element
    r.Books[i] = r.Books[len(r.Books)-1]
    r.Progress[i] = r.Progress[len(r.Progress)-1]
    // Shrink slice
    r.Books = r.Books[:len(r.Books)-1]
    r.Progress = r.Progress[:len(r.Progress)-1]
    return nil
}

func (r *ReadingList) GetProgress(isbn string) (int, error) {
    if isbn == "" {
        return -1, ErrISBN
    }
    i := r.bookIndex(isbn)
    if i == -1 {
        return -1, ErrMissing
    }
    return r.Progress[i], nil
}

func (r *ReadingList) SetProgress(p Progress) error {
    if p.ISBN == "" {
        return ErrISBN
    }
    i := r.bookIndex(p.ISBN)
    if i == -1 {
        return ErrMissing
    }
    if pages := r.Books[i].Pages; p.Pages > pages {
        p.Pages = pages
    }
    r.Progress[i] = p.Pages
    return nil
}

func (r *ReadingList) AdvanceProgress(p Progress) error {
    if p.ISBN == "" {
        return ErrISBN
    }
    i := r.bookIndex(p.ISBN)
    if i == -1 {
        return ErrMissing
    }
    remaining := r.Books[i].Pages - r.Progress[i]
    if remaining < p.Pages {
        p.Pages = remaining
    }
    r.Progress[i] += p.Pages
    return nil
}
```

**internal/ports/input/address_provider.go**
```go
package input

// AddressProvider is the input port for retrieving the server address.
type AddressProvider interface {
    GetAddress() string
}
```

**internal/ports/output/logger.go**
```go
package output

import "fmt"

// Logger is the output port for logging messages.
type Logger interface {
    Printf(format string, v ...interface{})
}
```

**internal/ports/rpc/client.go**
```go
package rpc

// RPCClient is the port for RPC calls.
type RPCClient interface {
    Call(method string, args interface{}, reply interface{}) error
    Close() error
}
```

**internal/ports/rpc/service.go**
```go
package rpc

import (
    "project/internal/domain"
)

// ReadingServicePort is the port for the reading service methods (domain-facing).
type ReadingServicePort interface {
    domain.ReadingService
}
```

**internal/adapters/input/cli_address_provider.go**
```go
package input

import (
    "log"
    "os"

    ports "project/internal/ports/input"
)

// CLIAddressProvider is the adapter for CLI address input.
type CLIAddressProvider struct{}

// NewCLIAddressProvider creates a new CLIAddressProvider.
func NewCLIAddressProvider() ports.AddressProvider {
    return &CLIAddressProvider{}
}

// GetAddress implements AddressProvider.
func (c *CLIAddressProvider) GetAddress() string {
    if len(os.Args) != 2 {
        log.Fatalln("Please specify an address.")
    }
    return os.Args[1]
}
```

**internal/adapters/output/log_adapter.go**
```go
package output

import (
    "log"

    ports "project/internal/ports/output"
)

// LogAdapter is the adapter for standard logging.
type LogAdapter struct{}

// NewLogAdapter creates a new LogAdapter.
func NewLogAdapter() ports.Logger {
    return &LogAdapter{}
}

// Printf implements Logger.
func (l *LogAdapter) Printf(format string, v ...interface{}) {
    log.Printf(format, v...)
}
```

**internal/adapters/rpc/http_client.go**
```go
package rpc

import (
    "net/rpc"

    ports "project/internal/ports/rpc"
)

// HTTPRPCClient is the adapter for HTTP-based RPC client.
type HTTPRPCClient struct {
    client *rpc.Client
}

// NewHTTPRPCClient creates a new HTTPRPCClient.
func NewHTTPRPCClient(addr string) (*HTTPRPCClient, error) {
    client, err := rpc.DialHTTP("tcp", addr)
    if err != nil {
        return nil, err
    }
    return &HTTPRPCClient{client: client}, nil
}

// Call implements RPCClient.
func (h *HTTPRPCClient) Call(method string, args interface{}, reply interface{}) error {
    return h.client.Call(method, args, reply)
}

// Close implements RPCClient.
func (h *HTTPRPCClient) Close() error {
    return h.client.Close()
}
```

**internal/adapters/rpc/http_server.go**
```go
package rpc

import (
    "net"
    "net/http"
    "net/rpc"

    ports "project/internal/ports/rpc"
    "project/internal/domain"
)

// RPCAdapter adapts the domain service for RPC registration.
type RPCAdapter struct {
    service ports.ReadingServicePort
}

// AddBook RPC method.
func (a *RPCAdapter) AddBook(b domain.Book, success *bool) error {
    err := a.service.AddBook(b)
    *success = (err == nil)
    return err
}

// RemoveBook RPC method.
func (a *RPCAdapter) RemoveBook(isbn string, success *bool) error {
    err := a.service.RemoveBook(isbn)
    *success = (err == nil)
    return err
}

// GetProgress RPC method.
func (a *RPCAdapter) GetProgress(isbn string, pages *int) error {
    var err error
    *pages, err = a.service.GetProgress(isbn)
    return err
}

// SetProgress RPC method.
func (a *RPCAdapter) SetProgress(p domain.Progress, success *bool) error {
    err := a.service.SetProgress(p)
    *success = (err == nil)
    return err
}

// AdvanceProgress RPC method.
func (a *RPCAdapter) AdvanceProgress(p domain.Progress, success *bool) error {
    err := a.service.AdvanceProgress(p)
    *success = (err == nil)
    return err
}

// RegisterHTTPServer registers the RPC adapter and starts the HTTP server.
func RegisterHTTPServer(service ports.ReadingServicePort, addr string) error {
    rpc.Register(&RPCAdapter{service: service})
    rpc.HandleHTTP()
    l, err := net.Listen("tcp", addr)
    if err != nil {
        return err
    }
    go http.Serve(l, nil)
    return nil
}
```

**internal/domain/client_service.go**
```go
package domain

import (
    "project/internal/ports/output"
    "project/internal/ports/rpc"
)

// ClientService is the domain service for making RPC calls.
type ClientService struct {
    rpcClient rpc.RPCClient
    logger    output.Logger
}

// NewClientService creates a new ClientService.
func NewClientService(rpc rpc.RPCClient, logger output.Logger) *ClientService {
    return &ClientService{
        rpcClient: rpc,
        logger:    logger,
    }
}

// CallMethod calls an RPC method and logs the result.
func (c *ClientService) CallMethod(method string, in interface{}, out interface{}) {
    var r interface{}
    err := c.rpcClient.Call(method, in, out)
    if err != nil {
        r = err
    } else {
        switch v := out.(type) {
        case *int:
            r = *v
        case *bool:
            r = *v
        default:
            r = out
        }
    }
    c.logger.Printf("%s: [%+v] -> %+v", method, in, r)
}
```

**main_client.go**
```go
package main

import (
    "log"

    "project/internal/adapters/input"
    "project/internal/adapters/output"
    "project/internal/adapters/rpc"
    "project/internal/domain"
)

func main() {
    addrProvider := input.NewCLIAddressProvider()
    addr := addrProvider.GetAddress()

    logger := output.NewLogAdapter()

    rpcClient, err := rpc.NewHTTPRPCClient(addr)
    if err != nil {
        log.Fatalln(err)
    }
    defer rpcClient.Close()

    clientSvc := domain.NewClientService(rpcClient, logger)

    const hp = "H.P. Lovecraft"
    var books = []domain.Book{
        {ISBN: "1540335534", Author: hp, Title: "The Call of Cthulhu", Pages: 36},
        {ISBN: "1980722803", Author: hp, Title: "The Dunwich Horror ", Pages: 53},
        {ISBN: "197620299X", Author: hp, Title: "The Shadow Over Innsmouth", Pages: 40},
        {ISBN: "1540335534", Author: hp, Title: "The Case of Charles Dexter Ward", Pages: 176},
    }

    clientSvc.CallMethod("ReadingService.GetProgress", books[0].ISBN, new(int))
    clientSvc.CallMethod("ReadingService.AddBook", books[0], new(bool))
    clientSvc.CallMethod("ReadingService.AddBook", books[0], new(bool))
    clientSvc.CallMethod("ReadingService.GetProgress", books[0].ISBN, new(int))
    clientSvc.CallMethod("ReadingService.AddBook", books[1], new(bool))
    clientSvc.CallMethod("ReadingService.AddBook", books[2], new(bool))
    clientSvc.CallMethod("ReadingService.AddBook", books[3], new(bool))
    clientSvc.CallMethod("ReadingService.SetProgress", domain.Progress{
        ISBN:  books[3].ISBN,
        Pages: 10,
    }, new(bool))
    clientSvc.CallMethod("ReadingService.GetProgress", books[3].ISBN, new(int))
    clientSvc.CallMethod("ReadingService.AdvanceProgress", domain.Progress{
        ISBN:  books[3].ISBN,
        Pages: 40,
    }, new(bool))
    clientSvc.CallMethod("ReadingService.GetProgress", books[3].ISBN, new(int))
}
```

**main_server.go**
```go
package main

import (
    "log"
    "net/http"
    "net/rpc"

    "project/internal/adapters/input"
    "project/internal/adapters/rpc"
    "project/internal/domain"
)

func main() {
    addrProvider := input.NewCLIAddressProvider()
    addr := addrProvider.GetAddress()

    list := &domain.ReadingList{}

    if err := rpc.RegisterHTTPServer(list, addr); err != nil {
        log.Fatalln(err)
    }

    log.Println("Server Started")

    // Block forever (http.Serve is in goroutine, but to match original blocking, adjust if needed)
    select {}
}
```

**go.mod**
```go
module project

go 1.21
```

