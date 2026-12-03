package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
)

func hashDomain(domain string) string {
	sum := sha256.Sum256([]byte(domain))
	return hex.EncodeToString(sum[:])[:12] // первые 12 символов
}

func Parse(data []byte) DB {
	var db DB
	err := json.Unmarshal(data, &db)
	if err != nil {
		fmt.Println("⚠️ Ошибка при парсинге данных")
		os.Exit(1)
	}
	return db
}

func ReadFile(file string) []byte {
	data, err := os.ReadFile(file)
	if err != nil {
		fmt.Println("⚠️ Ошибка при чтении файла")
		os.Exit(1)
	}
	return data
}

func WriteFile(file string, db DB) {
	data, err := json.MarshalIndent(db, "", "  ")
	if err != nil {
		fmt.Println("marshal error:", err)
		return
	}
	if err := os.WriteFile(db_file, data, 0644); err != nil {
		fmt.Println("write error:", err)
		return
	}
}
