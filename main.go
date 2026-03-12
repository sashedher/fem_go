package main

import (
	"fmt"
	"net/http"
	"time"

	"github.com/sashedher/fem_go/internal/app"
)

func main(){
	app, err := app.NewAppilication()
	if err != nil {
		panic(err)
	}

	app.Logger.Println("Starting the application...")

	http.HandleFunc("/health", healthCheck)
	server :=&http.Server{
		Addr: ":8080",
		IdleTimeout: time.Minute,
		ReadTimeout: 10 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	err = server.ListenAndServe()

	if err != nil{
		app.Logger.Fatal(err)
	}
}

func healthCheck(w http.ResponseWriter, r *http.Request){

	fmt.Fprintf(w,"ok\n")

}