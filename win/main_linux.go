package main

import (
	"log"
	"net/http"
)

func main() { status.Store("Test"); log.Fatal(http.ListenAndServe(addr, handler())) }
