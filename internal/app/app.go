package app

import (
	"log"
	"os"
)


type application struct{
	Logger *log.Logger
}

func NewAppilication()(*application, error){
	logger :=log.New(os.Stdout,"", log.Ldate|log.Ltime)

	app:=&application{
		Logger: logger,
	}

	return app, nil
}
