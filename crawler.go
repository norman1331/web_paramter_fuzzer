// crawler.go
package main

import (
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"sync"
	"time"

	"golang.org/x/net/publicsuffix"
)

type Crawler struct {
	config        *Config
	baseURL       *url.URL
	visited       map[string]bool
	params        map[string]*ParamInfo
	forms         []*FormInfo
	mu            sync.Mutex
	client        *http.Client
	userAgent     string
	customHeaders map[string]string
}

type ParamInfo struct {
	Path       string
	Method     string
	Parameters []Parameter
	URLs       []string
}

type Parameter struct {
	Name   string
	Values []string
}

type FormInfo struct {
	Action string
	Method string
	Fields []FormField
}

type FormField struct {
	Name  string
	Type  string
	Value string
}

func NewCrawler(config *Config) (*Crawler, error) {
	u, err := url.Parse(config.TargetURL)
	if err != nil {
		return nil, err
	}

	jar, err := cookiejar.New(&cookiejar.Options{
		PublicSuffixList: publicsuffix.List,
	})
	if err != nil {
		return nil, err
	}

	crawler := &Crawler{
		config:        config,
		baseURL:       u,
		visited:       make(map[string]bool),
		params:        make(map[string]*ParamInfo),
		forms:         make([]*FormInfo, 0),
		userAgent:     "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36",
		customHeaders: make(map[string]string),
		client: &http.Client{
			Timeout: time.Duration(config.Timeout) * time.Second,
			Jar:     jar,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= 10 {
					return fmt.Errorf("too many redirects")
				}
				return nil
			},
		},
	}

	// Parse custom headers
	if config.Headers != "" {
		crawler.parseCustomHeaders()
	}

	return crawler, nil
}

func (c *Crawler) parseCustomHeaders() {
	// Parse headers from format: "Header1:Value1,Header2:Value2"
	headers := parseHeaders(c.config.Headers)
	for k, v := range headers {
		c.customHeaders[k] = v
	}
}

func (c *Crawler) Start() {
	c.crawl(c.config.TargetURL, 0)
}

func (c *Crawler) Results() *CrawlResults {
	c.mu.Lock()
	defer c.mu.Unlock()

	return &CrawlResults{
		Params:      c.params,
		Forms:       c.forms,
		TotalURLs:   len(c.visited),
		TotalParams: len(c.params),
		TotalForms:  len(c.forms),
	}
}

func (c *Crawler) crawl(targetURL string, depth int) {
	if depth > c.config.MaxDepth {
		return
	}

	normalized := normalizeURL(targetURL)
	if normalized == "" {
		return
	}

	c.mu.Lock()
	if c.visited[normalized] {
		c.mu.Unlock()
		return
	}
	c.visited[normalized] = true
	c.mu.Unlock()

	parsedURL, err := url.Parse(targetURL)
	if err != nil {
		return
	}

	if parsedURL.Host != c.baseURL.Host {
		return
	}

	c.extractParams(parsedURL)

	if c.config.Verbose {
		fmt.Printf("[Depth %d] Crawling: %s\n", depth, targetURL)
	}

	req, err := http.NewRequest("GET", targetURL, nil)
	if err != nil {
		return
	}

	c.setRequestHeaders(req)

	resp, err := c.client.Do(req)
	if err != nil {
		if c.config.Verbose {
			fmt.Printf("[-] Error fetching %s: %v\n", targetURL, err)
		}
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusFound {
		if c.config.Verbose {
			fmt.Printf("[-] Status %d for %s\n", resp.StatusCode, targetURL)
		}
		return
	}

	contentType := resp.Header.Get("Content-Type")
	if !isHTML(contentType) {
		return
	}

	parser := NewHTMLParser(resp.Body)
	links, forms := parser.Parse(parsedURL)

	// Store forms
	c.mu.Lock()
	c.forms = append(c.forms, forms...)
	c.mu.Unlock()

	var wg sync.WaitGroup
	semaphore := make(chan struct{}, c.config.Concurrency)

	for _, link := range links {
		wg.Add(1)
		go func(l string) {
			defer wg.Done()
			semaphore <- struct{}{}
			defer func() { <-semaphore }()
			c.crawl(l, depth+1)
		}(link)
	}

	wg.Wait()
}

func (c *Crawler) setRequestHeaders(req *http.Request) {
	req.Header.Set("User-Agent", c.userAgent)

	for k, v := range c.customHeaders {
		req.Header.Set(k, v)
	}
}

func (c *Crawler) extractParams(u *url.URL) {
	if u.RawQuery == "" {
		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	key := fmt.Sprintf("%s?", u.Path)

	if _, exists := c.params[key]; !exists {
		c.params[key] = &ParamInfo{
			Path:       u.Path,
			Method:     "GET",
			Parameters: make([]Parameter, 0),
			URLs:       make([]string, 0),
		}
	}

	query := u.Query()
	for param, values := range query {
		c.addParameter(key, param, values)
	}

	c.params[key].URLs = append(c.params[key].URLs, u.String())
}

func (c *Crawler) addParameter(key, name string, values []string) {
	paramInfo := c.params[key]

	for i := range paramInfo.Parameters {
		if paramInfo.Parameters[i].Name == name {
			paramInfo.Parameters[i].Values = mergeUnique(paramInfo.Parameters[i].Values, values)
			return
		}
	}

	paramInfo.Parameters = append(paramInfo.Parameters, Parameter{
		Name:   name,
		Values: values,
	})
}

func (c *Crawler) PrintResults() {
	results := c.Results()

	fmt.Println("\n╔════════════════════════════════════════════════════════╗")
	fmt.Println("║              URL PARAMETERS DISCOVERED                 ║")
	fmt.Println("╚════════════════════════════════════════════════════════╝")

	if len(results.Params) == 0 {
		fmt.Println("\n[!] No URL parameters found.")
	} else {
		for _, info := range results.Params {
			fmt.Printf("\n┌─ Path: %s [%s]\n", info.Path, info.Method)
			fmt.Println("│")
			for _, param := range info.Parameters {
				fmt.Printf("├─ Parameter: %s\n", param.Name)
				if len(param.Values) > 0 && param.Values[0] != "" {
					fmt.Printf("│  └─ Sample values: %v\n", limitSlice(param.Values, 3))
				}
			}
			fmt.Printf("│  └─ Found in %d URL(s)\n", len(info.URLs))
			fmt.Println("└─")
		}
	}

	if len(results.Forms) > 0 {
		fmt.Println("\n╔════════════════════════════════════════════════════════╗")
		fmt.Println("║                  FORMS DISCOVERED                      ║")
		fmt.Println("╚════════════════════════════════════════════════════════╝")

		for i, form := range results.Forms {
			fmt.Printf("\n┌─ Form #%d\n", i+1)
			fmt.Printf("├─ Action: %s\n", form.Action)
			fmt.Printf("├─ Method: %s\n", form.Method)
			fmt.Println("├─ Fields:")
			for _, field := range form.Fields {
				fmt.Printf("│  └─ %s (%s)\n", field.Name, field.Type)
			}
			fmt.Println("└─")
		}
	}

	fmt.Println("\n╔════════════════════════════════════════════════════════╗")
	fmt.Println("║                      SUMMARY                           ║")
	fmt.Println("╚════════════════════════════════════════════════════════╝")
	fmt.Printf("  Total URLs crawled:        %d\n", results.TotalURLs)
	fmt.Printf("  Unique param endpoints:    %d\n", results.TotalParams)
	fmt.Printf("  Forms discovered:          %d\n", results.TotalForms)
	fmt.Println("════════════════════════════════════════════════════════")
}
