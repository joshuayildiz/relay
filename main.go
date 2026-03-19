package main

import (
	"encoding/json"
	"flag"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
)

var config struct {
	BaseURL string            `json:"baseURL"`
	Headers map[string]string `json:"headers"`
}

func main() {
	configPath := flag.String("c", "", "path to config file")
	flag.Parse()

	if *configPath == "" {
		log.Fatal("error: -c flag is required")
	}

	data, err := os.ReadFile(*configPath)
	if err != nil {
		log.Fatalf("error reading config file: %v", err)
	}

	if err := json.Unmarshal(data, &config); err != nil {
		log.Fatalf("error parsing config file: %v", err)
	}

	if _, err := url.Parse(config.BaseURL); err != nil {
		log.Fatalf("error: BaseURL is not a valid URL: %v", err)
	}

	http.HandleFunc("/", relay)
	log.Fatal(http.ListenAndServe("0.0.0.0:8787", nil))
}

func relay(w http.ResponseWriter, r *http.Request) {
	targetURL := config.BaseURL + r.URL.String()

	req, err := http.NewRequest(r.Method, targetURL, r.Body)
	if err != nil {
		http.Error(w, "Failed to create request", http.StatusInternalServerError)
		return
	}
	defer r.Body.Close()

	// Copy headers from incoming request
	for key, values := range r.Header {
		for _, value := range values {
			req.Header.Add(key, value)
		}
	}

	// Add/override with config headers
	for key, value := range config.Headers {
		req.Header.Set(key, value)
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		http.Error(w, "Failed to proxy request", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	// Copy response headers
	for key, values := range resp.Header {
		for _, value := range values {
			w.Header().Add(key, value)
		}
	}

	// Copy response status and body
	w.WriteHeader(resp.StatusCode)
	io.Copy(w, resp.Body)
}
