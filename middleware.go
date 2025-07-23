package main

import (
	"MusicBox/internal/limiter"
	"log"
	"net/http"
)

type Middleware func(http.HandlerFunc) http.HandlerFunc

func logger(utc *limiter.UserTImeoutChecker) Middleware {

	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			method := r.Method
			if len(method) == 0 {
				method = "GET"
			}

			ipAddr := r.RemoteAddr
			userData, exist := utc.Get(ipAddr)
			if !exist {
				utc.Add(ipAddr)
				userData, _ = utc.Get(ipAddr)
			}
			if !userData.IsActive() {
				w.Write([]byte("You're Blocked"))
				log.Printf("You are blocked since you made %v requests, wait until you get a reset", userData.Counter)
				return
			}
			userData.Increment()

			log.Printf("-URL: %v METHOD: %v", r.URL.Path, method)
			log.Printf("-USER_ADDR: %v Counter: %v", r.RemoteAddr, userData.Counter)
			next(w, r)
		}
	}
}
