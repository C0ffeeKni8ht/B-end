package config

import "fmt"

const (
	DBHost = "127.0.0.1"
	DBPort = "3306"
	DBUser = "root"
	DBPass = "PASSword"
	DBName = "assembler_db"
)

func DSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=true&clientFoundRows=true",
		DBUser, DBPass, DBHost, DBPort, DBName)
}

func ServerDSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/?charset=utf8mb4&multiStatements=true",
		DBUser, DBPass, DBHost, DBPort)
}
