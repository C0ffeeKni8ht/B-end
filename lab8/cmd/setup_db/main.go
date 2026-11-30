package main

import (
	"database/sql"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	_ "github.com/go-sql-driver/mysql"

	"lab8/config"
)

func main() {
	dir := flag.String("dir", "database", "каталог зі schema.sql і seed.sql")
	flag.Parse()

	db, err := sql.Open("mysql", config.ServerDSN())
	check(err)
	defer db.Close()
	if err := db.Ping(); err != nil {
		log.Fatalf("не вдалося підключитися до MySQL (чи запущений сервер?): %v", err)
	}

	for _, name := range []string{"schema.sql", "seed.sql"} {
		script, err := os.ReadFile(filepath.Join(*dir, name))
		check(err)
		fmt.Printf("Виконую %s ...\n", name)
		if _, err := db.Exec(string(script)); err != nil {
			log.Fatalf("помилка у %s: %v", name, err)
		}
	}

	fmt.Println("\nБазу даних створено. Кількість записів:")
	for _, table := range []string{"categories", "elements", "parameters", "element_parameters", "users"} {
		var n int
		check(db.QueryRow("SELECT COUNT(*) FROM " + config.DBName + "." + table).Scan(&n))
		fmt.Printf("  %-20s %d\n", table, n)
	}
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
