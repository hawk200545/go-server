package main

import (
	"fmt"
	"net/http"
)

func main()  {
	mux := http.NewServeMux()
	server := &http.Server{
			Addr: ":8080",					
			Handler: mux,
	}
	fileServer:= http.FileServer(http.Dir("assets"))
	mux.Handle("/assets/", http.StripPrefix("/assets/", fileServer))
	err := server.ListenAndServe()
	if err != nil{
		fmt.Print("Fatal error, cant serve at port 8080")
	}
}
