package main

import (
	"log"
	"os"

	"go_final_project/pkg/db"
	"go_final_project/pkg/server"
)

func main() {
	logger := log.New(os.Stdout, "", log.Ldate|log.Ltime)
	// подключение к базе данных
	if err := db.Init("scheduler.db"); err != nil {
		logger.Fatal(err)
	}

	defer func() {
		if err := db.Close(); err != nil {
			logger.Println("Ошибка закрытия БД", err)
		}
	}()
	// запуск сервера
	if err := server.Run(logger); err != nil {
		logger.Println("Критическая ошибка сервера", err)
		return
	}
}
