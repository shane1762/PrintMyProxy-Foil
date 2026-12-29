package main

import (
	"log"
	"net/http"
)

func main() { updates = newManager("test", false); log.Fatal(http.ListenAndServe(addr, handler())) }
