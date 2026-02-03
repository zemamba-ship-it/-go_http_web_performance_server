package main

import (
	"log"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	log.SetFlags(log.LstdFlags | log.Lmicroseconds)
	log.Println("tests: starting")
	start := time.Now()
	code := m.Run()
	log.Printf("tests: finished code=%d duration=%s", code, time.Since(start))
	os.Exit(code)
}

func TestCountRequestsSingle(t *testing.T) {
	req := "GET /metrics HTTP/1.1\r\nHost: 127.0.0.1\r\n\r\n"
	state := 0
	log.Printf("TestCountRequestsSingle: input_len=%d state=%d", len(req), state)
	if got := countRequests([]byte(req), &state); got != 1 {
		t.Fatalf("expected 1 request, got %d", got)
	}
	if state != 0 {
		t.Fatalf("expected state reset to 0, got %d", state)
	}
}

func TestCountRequestsPipeline(t *testing.T) {
	req := "GET /a HTTP/1.1\r\nHost: x\r\n\r\nGET /b HTTP/1.1\r\nHost: y\r\n\r\n"
	state := 0
	log.Printf("TestCountRequestsPipeline: input_len=%d state=%d", len(req), state)
	if got := countRequests([]byte(req), &state); got != 2 {
		t.Fatalf("expected 2 requests, got %d", got)
	}
}

func TestCountRequestsSplit(t *testing.T) {
	part1 := "GET / HTTP/1.1\r\nHost: x\r\n\r"
	part2 := "\n"
	state := 0
	log.Printf("TestCountRequestsSplit: part1_len=%d part2_len=%d", len(part1), len(part2))
	if got := countRequests([]byte(part1), &state); got != 0 {
		t.Fatalf("expected 0 requests, got %d", got)
	}
	if got := countRequests([]byte(part2), &state); got != 1 {
		t.Fatalf("expected 1 request after split, got %d", got)
	}
}

func TestPrecomputedResponses(t *testing.T) {
	if len(precomputedResponses) != 10000 {
		t.Fatalf("expected 10000 responses, got %d", len(precomputedResponses))
	}

	checkIdx := []int{0, 1, 42, 9999}
	log.Printf("TestPrecomputedResponses: indices=%v", checkIdx)
	for _, idx := range checkIdx {
		resp := string(precomputedResponses[idx])
		if !strings.HasPrefix(resp, "HTTP/1.1 200 OK\r\nContent-Length: ") {
			t.Fatalf("response %d missing header prefix", idx)
		}
		parts := strings.SplitN(resp, "\r\n\r\n", 2)
		if len(parts) != 2 {
			t.Fatalf("response %d missing header/body split", idx)
		}
		header := parts[0]
		body := parts[1]
		clPrefix := "HTTP/1.1 200 OK\r\nContent-Length: "
		clStr := strings.TrimPrefix(header, clPrefix)
		if strings.Contains(clStr, "\r\n") {
			clStr = strings.SplitN(clStr, "\r\n", 2)[0]
		}
		cl, err := strconv.Atoi(clStr)
		if err != nil {
			t.Fatalf("response %d bad content-length: %v", idx, err)
		}
		if cl != len(body) {
			t.Fatalf("response %d content-length mismatch: header=%d body=%d", idx, cl, len(body))
		}
		wantBody := `{"r":` + strconv.Itoa(idx) + `}`
		if body != wantBody {
			t.Fatalf("response %d body mismatch: got %q want %q", idx, body, wantBody)
		}
	}
}
