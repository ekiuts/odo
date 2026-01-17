# Odo

Odo is a simple application that converts `jpeg`, `jpg`, `png`, and `tiff` image files to Googles `webp` standard. Alternatively, it also converts `webp` files to `png`.

![Odo](odo.webp)

## Prerequisites

Googles' [Go language](https://go.dev) installed to enable building executables from source code.

## Build

From the root folder containing `main.go`, use the command that matches your environment:

### Windows & Mac:

``` zsh
go build -o odo .
```

### Linux:

``` zsh
GOOS=linux GOARCH=amd64 go build -o [name] .
```

## Run

``` zsh
odo
```

![Menu](menu.webp)

## License

Code is distributed under [The Unlicense](https://github.com/farghul/bowerbird/blob/main/LICENSE.md) and is part of the Public Domain.
