package main

import (
	"fmt"
	"net/http"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "Hello world from Magic Containers")
	})

	fmt.Println("Server listening on :8080")
	http.ListenAndServe(":8080", nil)
}
