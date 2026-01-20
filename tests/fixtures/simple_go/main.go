package main

import "fmt"

func main() {
	password := "12345678" // Hardcoded secret
	fmt.Printf("SQL Injection risk: %s", fmt.Sprintf("SELECT * FROM users WHERE id=%s", "1"))
	fmt.Println("Hello Go", password)
}
