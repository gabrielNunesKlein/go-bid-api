package main

import (
	"fmt"
	"os/exec"

	"github.com/joho/godotenv"
)

func main () {
	if err := godotenv.Load(); err != nil {
		panic(err)
	}

	cmd := exec.Command("tern", "migrate", "--migrations", 
		"./internal/store/pgstore/migrations", "--config", 
		"./internal/store/pgstore/migrations/tern.conf",
	)

	output, err := cmd.CombinedOutput()
	if err != nil {
		fmt.Println("Command executation falid ", err)
		fmt.Println("Output ", string(output))
		print(err)
	}

	fmt.Println("Command executed successfully ", string(output))
}

// C:\Users\gabri\Documents\Go Lange\gobid\cmd\terndotenv C:\Users\gabri\Documents\Go Lange\gobid\internal\store\pgstore