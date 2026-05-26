package main

import (
	"log"

	"github.com/LuizFelipeVPCrema/SistemaPersonagem/db"
)

func main() {
	database, err := db.Open(db.Config{
		Path:        "data/rpg.db",
		AutoMigrate: true,
	})
	if err != nil {
		log.Fatal(err)
	}
	defer database.Close()

	log.Println("Banco inicializado com sucesso.")
}
