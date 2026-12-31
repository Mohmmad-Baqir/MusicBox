package main

import (
	"MusicBox/internal/Limiter"
	"MusicBox/internal/utility"
	"log"
	"math"
	"net"
	"net/http"
	"strconv"
)

func rateLimit(limiter *Limiter.Limiter, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// RemoteAddr includes the port, which changes on every connection.
		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			ip = r.RemoteAddr
		}
		log.Printf("%s %s from %s", r.Method, r.URL.Path, ip)

		if ok, retryAfter := limiter.Allow(ip); !ok {
			w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(retryAfter.Seconds()))))
			utility.RespondWithError(w, http.StatusTooManyRequests, "Too many downloads, try again later")
			return
		}
		next(w, r)
	}
}
