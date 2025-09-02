package database

import (
	"context"
	"database/sql"
	"fmt"
	"gtools/ent"
	"gtools/env"

	"github.com/charmbracelet/log"

	_ "github.com/go-sql-driver/mysql"
)

func StartDatabase() *ent.Client {
	log.Info("Starting database...")

	MYSQL_URL := fmt.Sprintf("%v:%v@tcp(localhost:%v)/", env.GetEnv("MYSQL_USER"), env.GetEnv("MYSQL_PASSWORD"), env.GetEnv("MYSQL_PORT"))

	db, err := sql.Open("mysql", MYSQL_URL)

	if err != nil {
		panic(fmt.Sprintf("Error in open sql %v", err))
	}

	_, err = db.Exec("CREATE DATABASE IF NOT EXISTS gtools")

	if err != nil {
		panic(fmt.Sprintf("Error in create database gtools %v", err))
	}

	db.Close()

	client, err := ent.Open("mysql", MYSQL_URL+"gtools?parseTime=True")

	if err != nil {
		log.Error("Error in open database", err)
	}

	if err := client.Schema.Create(context.Background()); err != nil {
		log.Error("failed creating schema resources: %v", err)
	}

	log.Info("Database started")

	return client
}
