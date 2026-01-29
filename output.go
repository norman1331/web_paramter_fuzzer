package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type CrawlResults struct {
	Params      map[string]*ParamInfo
	Forms       []*FormInfo
	TotalURLs   int
	TotalParams int
	TotalForms  int
}

func SaveResults(results *CrawlResults, filename string) error {
	// Extract extension safely using filepath.Ext or string operations
	var ext string
	if idx := strings.LastIndex(filename, "."); idx >= 0 {
		ext = strings.ToLower(filename[idx:])
	}

	switch ext {
	case ".json":
		return saveJSON(results, filename)
	case ".txt":
		return saveTXT(results, filename)
	default:
		return saveJSON(results, filename+".json")
	}
}

func saveJSON(results *CrawlResults, filename string) error {
	data, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filename, data, 0644)
}

func saveTXT(results *CrawlResults, filename string) error {
	var sb strings.Builder

	sb.WriteString("URL PARAMETERS DISCOVERED\n")
	sb.WriteString(strings.Repeat("=", 60) + "\n\n")

	for _, info := range results.Params {
		sb.WriteString(fmt.Sprintf("Path: %s [%s]\n", info.Path, info.Method))
		for _, param := range info.Parameters {
			sb.WriteString(fmt.Sprintf("  - %s\n", param.Name))
			if len(param.Values) > 0 && param.Values[0] != "" {
				sb.WriteString(fmt.Sprintf("    Sample: %v\n", param.Values[0]))
			}
		}
		sb.WriteString(fmt.Sprintf("  URLs: %d\n\n", len(info.URLs)))
	}

	if len(results.Forms) > 0 {
		sb.WriteString("\nFORMS DISCOVERED\n")
		sb.WriteString(strings.Repeat("=", 60) + "\n\n")

		for i, form := range results.Forms {
			sb.WriteString(fmt.Sprintf("Form #%d\n", i+1))
			sb.WriteString(fmt.Sprintf("  Action: %s\n", form.Action))
			sb.WriteString(fmt.Sprintf("  Method: %s\n", form.Method))
			sb.WriteString("  Fields:\n")
			for _, field := range form.Fields {
				sb.WriteString(fmt.Sprintf("    - %s (%s)\n", field.Name, field.Type))
			}
			sb.WriteString("\n")
		}
	}

	sb.WriteString(fmt.Sprintf("\nSummary:\n"))
	sb.WriteString(fmt.Sprintf("  URLs: %d\n", results.TotalURLs))
	sb.WriteString(fmt.Sprintf("  Params: %d\n", results.TotalParams))
	sb.WriteString(fmt.Sprintf("  Forms: %d\n", results.TotalForms))

	return os.WriteFile(filename, []byte(sb.String()), 0644)
}
