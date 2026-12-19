package main

import (
	"crypto/sha256"
	"fmt"
	"os"
)

func main() {

	file, err := os.ReadFile("text.txt")
	if err != nil {
		fmt.Println(err)
	}

	inFile := string(file)

	//testString := "password"

	//fmt.Println("plaintext is ", testString)

	bytedString := []byte(inFile)

	hashit := sha256.Sum256(bytedString)

	fmt.Print("hash of plaintext is ")
	fmt.Printf("%x\n", hashit)

}
