# json-to-html

A CLI tool that transforms JSON data into HTML using [Templ](https://templ.guide/) templates.

## Installation

```bash
go install github.com/aaronfreeman/json-to-html@latest
```

Or build from source:

```bash
git clone git@github.com:aaronfreeman/json-to-html.git
cd json-to-html
templ generate
go build -o json-to-html .
```

## Usage

```bash
json-to-html -input <json-file> -template <template-name>
```

### Flags

- `-input` (required): Path to the JSON input file
- `-template` (default: "digest"): Template name to use

### Example

```bash
json-to-html -input example.json -template digest > output.html
```

## Available Templates

### digest

Email digest template for daily tech news. 

**JSON Schema:**

```json
{
  "date": "February 11, 2026",
  "sources": [
    {
      "name": "Hacker News",
      "icon": "🔥",
      "articles": [
        {
          "title": "Article Title",
          "url": "https://example.com/article",
          "description": "Optional description",
          "points": 100,
          "comments": 50
        }
      ]
    }
  ]
}
```

## Adding New Templates

1. Create a new `.templ` file in `templates/`
2. Define your data struct and template
3. Add a case in `main.go` to handle the new template name
4. Run `templ generate` to generate Go code
5. Rebuild

## Development

Requires:
- Go 1.23+
- [templ CLI](https://templ.guide/quick-start/installation)

```bash
# Generate templ files
templ generate

# Build
go build -o json-to-html .

# Test
./json-to-html -input example.json -template digest
```
