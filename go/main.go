package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

func main() {
	apiKey := os.Getenv("CRISPMADE_PDF_KEY")
	if apiKey == "" {
		fmt.Fprintln(os.Stderr, "Missing CRISPMADE_PDF_KEY environment variable")
		os.Exit(1)
	}

	body, _ := json.Marshal(map[string]any{
		"pageSize": "A4",
		"html":     `<h1>Statement of Work</h1><p>Generated via CrispMade PDF REST API with crisp print pagination.</p>`,
		"css":      `@page { margin: 20mm; @bottom-right { content: "Page " counter(page) " of " counter(pages); font-size: 9pt; color: #64748b; } } body { font-family: sans-serif; color: #0f172a; }`,
	})

	req, _ := http.NewRequest("POST", "https://pdf.crispmade.com/v1/pdf", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		errBody, _ := io.ReadAll(resp.Body)
		fmt.Fprintf(os.Stderr, "HTTP %d: %s\n", resp.StatusCode, string(errBody))
		os.Exit(1)
	}

	pdf, _ := io.ReadAll(resp.Body)
	if err := os.WriteFile("statement.pdf", pdf, 0644); err != nil {
		panic(err)
	}
	fmt.Printf("Saved statement.pdf (%d bytes, pages=%s)\n", len(pdf), resp.Header.Get("X-Page-Count"))
}
