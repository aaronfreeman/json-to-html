package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/aaronfreeman/json-to-html/templates"
)

func main() {
	inputFile := flag.String("input", "", "JSON input file (required)")
	templateName := flag.String("template", "digest", "Template name to use")
	flag.Parse()

	if *inputFile == "" {
		fmt.Fprintln(os.Stderr, "Error: -input flag is required")
		flag.Usage()
		os.Exit(1)
	}

	data, err := os.ReadFile(*inputFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading input file: %v\n", err)
		os.Exit(1)
	}

	switch *templateName {
	case "digest":
		var digestData templates.DigestData
		if err := json.Unmarshal(data, &digestData); err != nil {
			fmt.Fprintf(os.Stderr, "Error parsing JSON: %v\n", err)
			os.Exit(1)
		}
		if err := templates.DigestEmail(digestData).Render(context.Background(), os.Stdout); err != nil {
			fmt.Fprintf(os.Stderr, "Error rendering template: %v\n", err)
			os.Exit(1)
		}
	default:
		fmt.Fprintf(os.Stderr, "Unknown template: %s\n", *templateName)
		fmt.Fprintln(os.Stderr, "Available templates: digest")
		os.Exit(1)
	}
}
