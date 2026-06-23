package database

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
)

type Database struct {
	db *sql.DB
}

func Connect(username, password, dbname string) (*Database, error) {
	db, err := sql.Open("mysql", username+":"+password+"@/"+dbname)
	if err != nil {
		return nil, err
	}

	return &Database{
		db: db,
	}, nil
}

func (database Database) GetWord() (string, error) {
	rows, err := database.db.Query("SELECT word FROM words WHERE sent = false LIMIT 1;")
	if err != nil {
		return "", err
	}
	defer rows.Close()

	if !rows.Next() {
		return "", fmt.Errorf("No word")
	}

	var word string

	if err := rows.Scan(&word); err != nil {
		return "", err
	}

	return word, nil
}

func (database Database) SentWord(word, botResponse string) error {
	_, err := database.db.Exec("UPDATE words SET sent = true, bot_response = ? WHERE word = ?;", botResponse, word)
	return err
}

func (database Database) GetLanguages() ([]string, error) {
	rows, err := database.db.Query("SELECT language FROM languages;")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	words := []string{}

	for {
		if !rows.Next() {
			break
		}

		word := ""

		if err := rows.Scan(&word); err != nil {
			return nil, err
		}

		words = append(words, word)
	}

	return words, nil
}

func (database Database) SetLanguages(languages []string) error {
	tx, err := database.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.Exec("DELETE FROM languages;")
	if err != nil {
		return err
	}

	for _, language := range languages {
		_, err = tx.Exec("INSERT INTO languages (language) VALUES (?);", language)
		if err != nil {
			return err
		}
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	return nil
}

func (database Database) AddWord(word string) error {
	_, err := database.db.Exec("INSERT INTO words (word) VALUES (?);", word)
	return err
}

func (database Database) HasWord(word string) (bool, error) {
	rows, err := database.db.Query("SELECT COUNT(word) FROM words WHERE word = ?;", word)
	if err != nil {
		return false, err
	}

	rows.Next()

	var count int

	if err := rows.Scan(&count); err != nil {
		return false, err
	}

	return count > 0, nil
}

func (database Database) Close() {
	database.db.Close()
}
