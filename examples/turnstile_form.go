//go:build ignore

// Turnstile solver with net/http: find the sitekey, solve, submit the form.
//
// Usage: CAPBYPASS_API_KEY=... go run examples/turnstile_form.go https://your-site.com/login
package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"regexp"
	"time"

	"github.com/CapBypass-Development/capbypass-sdk-go"
)

var sitekeyPattern = regexp.MustCompile(`data-sitekey="(0x[\w-]+)"`)

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: go run examples/turnstile_form.go <url>")
	}
	pageURL := os.Args[1]

	client, err := capbypass.NewClient("")
	if err != nil {
		log.Fatal(err)
	}

	jar, err := cookiejar.New(nil)
	if err != nil {
		log.Fatal(err)
	}
	session := &http.Client{Jar: jar, Timeout: 30 * time.Second}

	page, err := session.Get(pageURL)
	if err != nil {
		log.Fatal(err)
	}
	html, err := io.ReadAll(page.Body)
	page.Body.Close()
	if err != nil {
		log.Fatal(err)
	}
	match := sitekeyPattern.FindSubmatch(html)
	if match == nil {
		log.Fatal("no data-sitekey in the HTML, look for turnstile.render() in the scripts")
	}

	solution, err := client.Solve(capbypass.Task{
		"type":       capbypass.TaskTypeTurnstileProxyLess,
		"websiteURL": pageURL,
		"websiteKey": string(match[1]),
	}, 120)
	if err != nil {
		log.Fatal(err)
	}

	// Replace with the fields of your own form.
	response, err := session.PostForm(pageURL, url.Values{
		"email":                 {"you@example.com"},
		"cf-turnstile-response": {solution["token"].(string)},
	})
	if err != nil {
		log.Fatal(err)
	}
	defer response.Body.Close()
	fmt.Println("Form answered", response.Status)
}
