package main

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

func (c *Crawler) Authenticate() error {
	switch c.config.AuthType {
	case "bearer":
		return c.authBearer()
	case "basic":
		return c.authBasic()
	case "cookie":
		return c.authCookie()
	case "form":
		return c.authForm()
	case "":
		return nil
	default:
		return fmt.Errorf("unsupported auth type: %s", c.config.AuthType)
	}
}

func (c *Crawler) authBearer() error {
	if c.config.AuthToken == "" {
		return fmt.Errorf("bearer token required")
	}
	c.customHeaders["Authorization"] = "Bearer " + c.config.AuthToken
	fmt.Println("[+] Bearer token authentication configured")
	return nil
}

func (c *Crawler) authBasic() error {
	if c.config.AuthUser == "" || c.config.AuthPass == "" {
		return fmt.Errorf("username and password required for basic auth")
	}

	auth := c.config.AuthUser + ":" + c.config.AuthPass
	encoded := base64.StdEncoding.EncodeToString([]byte(auth))
	c.customHeaders["Authorization"] = "Basic " + encoded

	fmt.Println("[+] Basic authentication configured")
	return nil
}

func (c *Crawler) authCookie() error {
	if c.config.Cookie == "" {
		return fmt.Errorf("cookie string required")
	}

	c.customHeaders["Cookie"] = c.config.Cookie
	fmt.Println("[+] Cookie authentication configured")
	return nil
}

func (c *Crawler) authForm() error {
	if c.config.FormLoginURL == "" || c.config.FormUser == "" || c.config.FormPass == "" {
		return fmt.Errorf("form login requires: form-login-url, form-user, form-pass")
	}

	fmt.Println("[*] Attempting form-based authentication...")

	formData := url.Values{}
	formData.Set(c.config.FormUserField, c.config.FormUser)
	formData.Set(c.config.FormPassField, c.config.FormPass)

	req, err := http.NewRequest("POST", c.config.FormLoginURL, strings.NewReader(formData.Encode()))
	if err != nil {
		return fmt.Errorf("failed to create login request: %v", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", c.userAgent)

	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("login request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusFound && resp.StatusCode != http.StatusMovedPermanently {
		return fmt.Errorf("login failed with status: %d", resp.StatusCode)
	}

	// Cookies are automatically stored in the jar
	fmt.Println("[+] Form authentication successful")
	return nil
}
