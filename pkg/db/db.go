package db

import (
	"database/sql"
	"fmt"
	"os"

	_ "modernc.org/sqlite"
)

var (
	// Глобальная переменная для хранения открытой базы данных
	DB *sql.DB
	// SQL-команды для создания таблицы и индекса
	schema = `
    CREATE TABLE scheduler (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        date CHAR(8) NOT NULL DEFAULT "",
        title VARCHAR(255) NOT NULL,
        comment TEXT,
        repeat VARCHAR(128)
    );
    CREATE INDEX idx_date ON scheduler (date);
`
)

// Init инициализирует базу данных, создавая таблицу, если она не существует.
func Init(dbFile string) error {

	// Получаем путь к файлу базы данных из переменной окружения
	//dbFile := os.Getenv("TODO_DBFILE")
	//if dbFile == "" {
	//	dbFile = "default.db"
	//}

	// Проверяем существование файла базы данных
	_, err := os.Stat(dbFile)
	install := os.IsNotExist(err)

	// Открываем базу данных
	DB, err = sql.Open("sqlite", dbFile)
	if err != nil {
		fmt.Printf("Failed to open DB: %v\n", err) // логируем ошибку
		return err
	}
	//defer DB.Close() // Закрываем соединение, когда функция завершится
	err = DB.Ping()
	if err != nil {
		fmt.Printf("Failed to ping DB: %v\n", err)
		return err
	}

	// Если нужно установить базу данных, выполняем SQL-команды
	if install {
		_, err = DB.Exec(schema)
		if err != nil {
			fmt.Printf("Failed to create table: %v\n", err)
			return err
		}
	}

	return nil
}
func Close() error {
	if DB != nil {
		return DB.Close()
	}
	return nil
}
