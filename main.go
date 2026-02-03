package main

import (
	"gtools/api"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	api.SetupApi()
}
