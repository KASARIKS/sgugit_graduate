package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

func main() {
	var textedPassword string

	for {
		fmt.Print("Input password for encrypting: ")
		fmt.Scanln(&textedPassword)
		encryptedPassword := sha256.Sum256([]byte(textedPassword))
		fmt.Println(hex.EncodeToString(encryptedPassword[:]))
	}
}
