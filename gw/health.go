package main

import (
	"fmt"
	"net/http"
	"time"
)

type BackendHealth struct {
	Name   string `json:"name"`
	URL    string `json:"url"`
	Status string `json:"status"`
	Error  string `json:"error,omitempty"`
}

var healthClient = &http.Client{Timeout: 2 * time.Second}

func checkBackendHealth(backend Backend) BackendHealth {
	result := BackendHealth{Name: backend.Name, URL: backend.URL, Status: "down"}

	resp, err := healthClient.Get(backend.URL + "/health")
	if err != nil {
		result.Error = err.Error()
		return result
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		result.Error = fmt.Sprintf("health check returned status %d", resp.StatusCode)
		return result
	}

	result.Status = "up"
	return result
}
