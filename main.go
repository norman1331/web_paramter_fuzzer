package main

import (
	"flag"
	"fmt"
	"log"
	"os"
)

func main() {
	config := &Config{}

	flag.StringVar(&config.TargetURL, "url", "", "Target URL to crawl (required)")
	flag.IntVar(&config.MaxDepth, "depth", 3, "Maximum crawl depth")
	flag.IntVar(&config.Concurrency, "concurrency", 5, "Number of concurrent requests")
	flag.IntVar(&config.Timeout, "timeout", 10, "Request timeout in seconds")
	flag.StringVar(&config.AuthType, "auth-type", "", "Authentication type (bearer, basic, cookie, form)")
	flag.StringVar(&config.AuthToken, "auth-token", "", "Bearer token for authentication")
	flag.StringVar(&config.AuthUser, "auth-user", "", "Username for basic auth")
	flag.StringVar(&config.AuthPass, "auth-pass", "", "Password for basic auth")
	flag.StringVar(&config.Cookie, "cookie", "", "Cookie string for authentication")
	flag.StringVar(&config.FormLoginURL, "form-login-url", "", "Form login URL")
	flag.StringVar(&config.FormUser, "form-user", "", "Form login username")
	flag.StringVar(&config.FormPass, "form-pass", "", "Form login password")
	flag.StringVar(&config.FormUserField, "form-user-field", "username", "Form username field name")
	flag.StringVar(&config.FormPassField, "form-pass-field", "password", "Form password field name")
	flag.StringVar(&config.Output, "output", "", "Output file (json, txt)")
	flag.BoolVar(&config.Verbose, "verbose", false, "Verbose output")
	flag.StringVar(&config.Headers, "headers", "", "Custom headers (key:value,key:value)")
	flag.Parse()

	if config.TargetURL == "" {
		fmt.Println("Error: -url flag is required")
		flag.Usage()
		os.Exit(1)
	}

	fmt.Println("╔════════════════════════════════════════════════════════╗")
	fmt.Println("║        Web URL Parameter Fuzzer v2.0                   ║")
	fmt.Println("╚════════════════════════════════════════════════════════╝")
	fmt.Printf("\n[*] Target: %s\n", config.TargetURL)
	fmt.Printf("[*] Max Depth: %d\n", config.MaxDepth)
	fmt.Printf("[*] Concurrency: %d\n", config.Concurrency)
	if config.AuthType != "" {
		fmt.Printf("[*] Authentication: %s\n", config.AuthType)
	}
	fmt.Println()

	crawler, err := NewCrawler(config)
	if err != nil {
		log.Fatalf("Error creating crawler: %v\n", err)
	}

	// Perform authentication if configured
	if err := crawler.Authenticate(); err != nil {
		log.Fatalf("Authentication failed: %v\n", err)
	}

	// Start crawling
	crawler.Start()

	// Print and save results
	crawler.PrintResults()

	if config.Output != "" {
		if err := SaveResults(crawler.Results(), config.Output); err != nil {
			log.Printf("Error saving results: %v\n", err)
		} else {
			fmt.Printf("\n[*] Results saved to: %s\n", config.Output)
		}
	}
}
