package main

import (
	"fmt"
	"os/exec"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		panic("Error loading .env file")
	}

	cmd := exec.Command(
		"tern",
		"migrate",
		"--migrations",
		"./database/migrations",
		"--config",
		"./database/migrations/tern.conf",
	)

	output, err := cmd.CombinedOutput()
	if err != nil {
		fmt.Println("error executing command:", err)
		fmt.Println("output:", string(output))
		panic(err)
	}

	fmt.Println("command executed successfully", string(output))
}
