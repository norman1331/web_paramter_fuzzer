// config.go
package main

type Config struct {
	TargetURL     string
	MaxDepth      int
	Concurrency   int
	Timeout       int
	AuthType      string
	AuthToken     string
	AuthUser      string
	AuthPass      string
	Cookie        string
	FormLoginURL  string
	FormUser      string
	FormPass      string
	FormUserField string
	FormPassField string
	Output        string
	Verbose       bool
	Headers       string
}
