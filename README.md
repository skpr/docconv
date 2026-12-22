# docconv

[![GoDoc](https://godoc.org/code.sajari.com/docconv?status.svg)](https://godoc.org/code.sajari.com/docconv)
[![Build Status](https://travis-ci.org/sajari/docconv.svg?branch=master)](https://travis-ci.org/sajari/docconv)

A Go wrapper library to convert PDF, DOC, DOCX, XML, HTML, RTF, ODT, Pages documents and images (see optional dependencies below) to plain text.

> **Note for returning users:** the Go import path for this package been moved to `code.sajari.com/docconv`.

## Installation

If you haven't setup Go before, you first need to [install Go](https://golang.org/doc/install).

To fetch and build the code:

    $ go get code.sajari.com/docconv/...

This will also build the command line tool `docd` into `$GOPATH/bin`. Make sure that `$GOPATH/bin` is in your `PATH` environment variable.

## Build

```
docker run -it -v $(pwd):/go/src/github.com/skpr/docconv -w /go/src/github.com/skpr/docconv golang:1.23-alpine3.11 /bin/sh -c "./build.sh 3.11"
docker run -it -v $(pwd):/go/src/github.com/skpr/docconv -w /go/src/github.com/skpr/docconv golang:1.23-alpine3.12 /bin/sh -c "./build.sh 3.12"
docker run -it -v $(pwd):/go/src/github.com/skpr/docconv -w /go/src/github.com/skpr/docconv golang:1.23-alpine3.13 /bin/sh -c "./build.sh 3.13"
```

## Dependencies

tidy, wv, popplerutils, unrtf, https://github.com/JalfResi/justext

Example install of dependencies (not all systems):

    $ sudo apt-get install poppler-utils wv unrtf tidy
    $ go get github.com/JalfResi/justext

### Optional dependencies

To add image support to the `docconv` library you first need to [install and build gosseract](https://github.com/otiai10/gosseract/tree/v2.2.4).

Now you can add `-tags ocr` to any `go` command when building/fetching/testing `docconv` to include support for processing images:

    $ go get -tags ocr code.sajari.com/docconv/...

This may complain on macOS, which you can fix by installing [tesseract](https://tesseract-ocr.github.io) via brew:

    $ brew install tesseract

## docd tool

The `docd` tool converts a document from the command line and prints its plain text:

    $ docd -input document.pdf

### Optional flags

- `readability-length-low` - sets the readability length low for HTML documents
- `readability-length-high` - sets the readability length high for HTML documents
- `readability-stopwords-low` - sets the readability stopwords low for HTML documents
- `readability-stopwords-high` - sets the readability stopwords high for HTML documents
- `readability-max-link-density` - sets the readability max link density for HTML documents
- `readability-max-heading-distance` - sets the readability max heading distance for HTML documents
- `readability-use-classes` - comma separated list of readability classes to use for HTML documents

## Example usage (code)

> Note: this assumes you have the [dependencies](#dependencies) installed.

```go
package main

import (
	"fmt"
	"log"

	"code.sajari.com/docconv"
)

func main() {
	res, err := docconv.ConvertPath("your-file.pdf")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(res)
}
```
