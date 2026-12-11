// Command fixtureserve serves one fixture site from testdata/sites. The demo, the
// walkthrough, docker compose and the Action's CI job point crawl-ready at it.
package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/issamYahiaoui/ai-crawl-readiness/internal/testsite"
)

func main() {
	site := flag.String("site", "good", "fixture site under testdata/sites")
	addr := flag.String("addr", "127.0.0.1:8080", "listen address")
	delay := flag.Duration("delay", 0, "delay before every response")
	deny := flag.String("deny-agent", "", "answer 403 to requests whose User-Agent contains this, such as GPTBot")
	check := flag.String("check", "", "instead of serving, exit 0 if this URL answers 200 (for health checks)")
	flag.Parse()
	if *check != "" {
		os.Exit(healthy(*check))
	}
	handler := testsite.Handler(testsite.Dir(*site), *delay)
	if *deny != "" {
		handler = testsite.DenyAgent(handler, *deny)
	}
	srv := &http.Server{Addr: *addr, Handler: handler, ReadHeaderTimeout: 5 * time.Second}
	log.Printf("serving %s on http://%s", *site, *addr)
	log.Fatal(srv.ListenAndServe())
}

func healthy(url string) int {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 1
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 1
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 1
	}
	return 0
}
