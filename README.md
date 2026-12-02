# GoMathX

[![Go Reference](https://pkg.go.dev/badge/github.com/gomathx/gomathx.svg)](https://pkg.go.dev/github.com/gomathx/gomathx)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

GoMathX is a lightweight, easy-to-use mathematics
library for the Go programming language.

## Features

- Addition and subtraction
- Multiplication and division
- Square calculation
- Prime number detection
- Minimum and maximum values
- No external dependencies
- Cube calculation
- Even number detection
- Odd number detection
- Average calculation

## Installation

```bash
go get github.com/gomathx/gomathx
```

## Usage

```go
package main

import (
    "fmt"
    "github.com/gomathx/gomathx"
)

func main() {
    fmt.Println(gomathx.Add(10, 20))
    fmt.Println(gomathx.Square(5))
    fmt.Println(gomathx.IsPrime(17))
}
```

## Documentation

https://pkg.go.dev/github.com/gomathx/gomathx

## Testing

```bash
go test -v ./...
```

## License

GoMathX is released under the MIT License.