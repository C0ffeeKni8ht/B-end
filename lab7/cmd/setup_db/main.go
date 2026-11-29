package main

import (
	"database/sql"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	_ "github.com/go-sql-driver/mysql"
)

const DefaultDSN = "root:PASSword@tcp(127.0.0.1:3306)/assembler_db?charset=utf8mb4&parseTime=true&clientFoundRows=true"

func main() {
	dsn := flag.String("dsn", envOr("DB_ADMIN_DSN", DefaultDSN), "рядок підключення до сервера MySQL (без бази, з multiStatements=true)")
	dir := flag.String("dir", "database", "каталог зі schema.sql і seed.sql")
	flag.Parse()

	db, err := sql.Open("mysql", *dsn)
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
	for _, table := range []string{"categories", "elements", "parameters", "element_parameters"} {
		var n int
		check(db.QueryRow("SELECT COUNT(*) FROM assembler_db." + table).Scan(&n))
		fmt.Printf("  %-20s %d\n", table, n)
	}
}

func envOr(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
