# Go Quote Web Scraper

A simple Go web scraper that fetches quotes and their authors from [quotes.toscrape.com](http://quotes.toscrape.com).

## Prerequisites

- [Go](https://go.dev/dl/) 1.21 or later

## Setup

```bash
git clone https://github.com/Exterval/GolangQuoteScraper.git
cd Golang
go mod download
```

## Run

```bash
go run ./cmd/server
```

When prompted, enter:

```
quotes.toscrape.com
```

## Example Output

```
"The world as we have created it is a process of our thinking. It cannot be changed without changing our thinking." - Albert Einstein
"It is our choices, Harry, that show what we truly are, far more than our abilities." - J.K. Rowling
...
```

## How It Works

1. Takes a website URL as input
2. Prepends `https://` and makes a GET request
3. Parses the HTML using [soup](https://github.com/anaskhan96/soup)
4. Extracts quotes and authors from `<div class="quote">` elements
5. Prints each quote paired with its author

## Project Structure

```
Golang/
├── api.go              # Api type with Get, StringBuilder, and Soupify functions
├── cmd/
│   └── server/
│       └── main.go     # Entry point
├── go.mod
└── README.md
```

## License

MIT
