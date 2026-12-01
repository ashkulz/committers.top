package net

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"
)

// The second of two requests waits for what the first response's headers ask.
func TestWaitsForRateLimit(t *testing.T) {
	defer func() { sleep, resumeAt = time.Sleep, time.Time{} }()
	reset := strconv.FormatInt(time.Now().Add(20*time.Minute).Unix(), 10)
	for _, test := range []struct {
		status int
		header map[string]string
		wait   time.Duration
	}{
		{200, map[string]string{"X-RateLimit-Remaining": "1", "X-RateLimit-Reset": reset}, 0},
		{200, map[string]string{"X-RateLimit-Remaining": "0", "X-RateLimit-Reset": reset}, 20 * time.Minute},
		{403, map[string]string{"Retry-After": "120"}, 2 * time.Minute},
		{403, map[string]string{"X-RateLimit-Remaining": "500"}, time.Minute},
	} {
		var waited time.Duration
		sleep, resumeAt = func(d time.Duration) { waited = d }, time.Time{}
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			for name, value := range test.header {
				w.Header().Set(name, value)
			}
			w.WriteHeader(test.status)
		}))
		request := MakeRequester(server.Client())
		for i := 0; i < 2; i++ {
			req, _ := http.NewRequest("GET", server.URL, nil)
			request(req)
		}
		server.Close()
		if waited.Round(time.Minute) != test.wait {
			t.Errorf("%v: waited %v, want %v", test.header, waited, test.wait)
		}
	}
}

// A timeout's 502 is an error, not a body to parse.
func TestServerErrorIsAnError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(502) }))
	defer server.Close()
	req, _ := http.NewRequest("GET", server.URL, nil)
	if _, err := MakeRequester(server.Client())(req); err == nil {
		t.Error("a 502 was returned as a body")
	}
}
