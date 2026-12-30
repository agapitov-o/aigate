package main

import (
	"log"
	"net/http"
	_ "net/http/pprof"
)

func main() {

	go func() {
		log.Println("pprof listening oh :6060")

		err := http.ListenAndServe("127.0.0.1:6060", nil)
		if err != nil {
			log.Println(err)
		}

	}()

	router := NewRouter()

	log.Println("Server started on :8080")
	log.Fatal(http.ListenAndServe(":8080", router))
}
