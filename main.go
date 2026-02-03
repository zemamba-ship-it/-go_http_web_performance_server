package main

import (
	"log"
	"net"
	"runtime"
	"strconv"
	"sync/atomic"
	"time"
)

type xorShift64 struct{ x uint64 }

func (r *xorShift64) next() uint64 {
	x := r.x
	x ^= x << 7
	x ^= x >> 9
	x ^= x << 8
	r.x = x
	return x
}

var precomputedResponses [10000][]byte
var seedCounter uint64
var reqCounter uint64

func init() {
	const headerPrefix = "HTTP/1.1 200 OK\r\nContent-Length: "
	const headerSuffix = "\r\nConnection: keep-alive\r\n\r\n"

	for i := 0; i < len(precomputedResponses); i++ {
		body := make([]byte, 0, 16)
		body = append(body, `{"r":`...)
		body = strconv.AppendInt(body, int64(i), 10)
		body = append(body, `}`...)

		resp := make([]byte, 0, len(headerPrefix)+len(headerSuffix)+len(body)+8)
		resp = append(resp, headerPrefix...)
		resp = strconv.AppendInt(resp, int64(len(body)), 10)
		resp = append(resp, headerSuffix...)
		resp = append(resp, body...)
		precomputedResponses[i] = resp
	}
}

func main() {
	runtime.GOMAXPROCS(runtime.NumCPU())

	ln, err := net.Listen("tcp4", ":8007")
	if err != nil {
		log.Printf("Listen error on :8007: %v\n", err)
		return
	}
	log.Println("Full Dynamic JSON Server on :8007")

	go func() {
		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()
		var prev uint64
		for range ticker.C {
			cur := atomic.LoadUint64(&reqCounter)
			rps := cur - prev
			prev = cur
			log.Printf("rps=%d total=%d", rps, cur)
		}
	}()

	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Printf("accept error: %v", err)
			continue
		}
		go func(c net.Conn) {
			defer c.Close()
			if tcp, ok := c.(*net.TCPConn); ok {
				_ = tcp.SetNoDelay(true)
				_ = tcp.SetReadBuffer(4 << 20)
				_ = tcp.SetWriteBuffer(4 << 20)
			}
			// Локальный быстрый PRNG
			seed := uint64(time.Now().UnixNano()) ^ atomic.AddUint64(&seedCounter, 0x9e3779b97f4a7c15)
			r := xorShift64{x: seed}

			const flushBytes = 512 * 1024
			tmp := make([]byte, 64*1024)
			out := make([]byte, 0, 512*1024)
			state := 0

			for {
				n, err := c.Read(tmp)
				if n > 0 {
					reqs := countRequests(tmp[:n], &state)

					if reqs > 0 {
						atomic.AddUint64(&reqCounter, uint64(reqs))
						for j := 0; j < reqs; j++ {
							randomVal := int(r.next() % 10000)
							out = append(out, precomputedResponses[randomVal]...)
							if len(out) >= flushBytes {
								if _, werr := c.Write(out); werr != nil {
									return
								}
								out = out[:0]
							}
						}
						if len(out) > 0 {
							if _, werr := c.Write(out); werr != nil {
								return
							}
							out = out[:0]
						}
					}
				}

				if err != nil {
					return
				}
			}
		}(conn)
	}
}

func countRequests(data []byte, state *int) int {
	reqs := 0
	s := *state
	for i := 0; i < len(data); i++ {
		b := data[i]
		switch s {
		case 0:
			if b == '\r' {
				s = 1
			}
		case 1:
			if b == '\n' {
				s = 2
			} else if b == '\r' {
				s = 1
			} else {
				s = 0
			}
		case 2:
			if b == '\r' {
				s = 3
			} else {
				s = 0
			}
		case 3:
			if b == '\n' {
				reqs++
				s = 0
			} else if b == '\r' {
				s = 1
			} else {
				s = 0
			}
		}
	}
	*state = s
	return reqs
}
