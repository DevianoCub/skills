package main

import (
	"crypto/sha256"
	//"flag"
	"fmt"
	"io"
	"os"
)

func hashFunc() {

	file, err := os.Open(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	defer file.Close()

	hash := sha256.New()

	if _, err := io.Copy(hash, file); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	sum := hash.Sum(nil)

	fmt.Printf("%x\n", string(sum))

}

func main() {
	args := os.Args
	for i, arg := range args {
		fmt.Printf("Arg %d, value: '%s'\n", i, arg)
	}

	hashFunc()
}
