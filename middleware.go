package main

import (
	"log"
	"net/http"
)

type Middleware func(http.HandlerFunc) http.HandlerFunc

func logger(utc *UserTImeoutChecker) Middleware {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			method := r.Method

			if len(method) == 0 {
				method = "GET"
			}
			ipAddr := r.RemoteAddr
			userData, exist := utc.get(ipAddr)
			if !exist {
				utc.add(ipAddr)
				userData, _ = utc.get(ipAddr)
			}
			if !userData.isActive() {
				w.Write([]byte("You're Blocked"))
				log.Printf("You are blocked since you made %v requests, wait until you get a reset", userData.Counter)
				return
			}
			userData.increment()

			log.Printf("-URL: %v METHOD: %v", r.URL.Path, method)
			log.Printf("-USER_ADDR: %v Counter: %v", r.RemoteAddr, userData.Counter)
			next(w, r)
		}
	}
}
