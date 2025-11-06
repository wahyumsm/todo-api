package main

import (
	"github.com/username/todo-api/config"
	"github.com/username/todo-api/routes"
)

func main() {
	db := config.ConnectDB()
	routes.SetupRoutes(db)
}
