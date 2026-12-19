package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
)

func hashFunc() {

	file, err := os.Open("text.txt")

	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return
	}

	defer file.Close()

	hash := sha256.New()

	if _, err := io.Copy(hash, file); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return
	}

	sum := hash.Sum(nil)

	fmt.Printf("%x\n", string(sum))

}

func main() {
	hashFunc()
}
