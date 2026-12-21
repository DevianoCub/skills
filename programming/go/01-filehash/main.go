package main

import (
	"crypto/sha256"
	//"flag"
	"fmt"
	"io"
	"os"
)

func hashFunc(argum string) {

	file, err := os.Open(argum)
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

	if len(os.Args) < 2 {
		fmt.Println("error: select atleast 1 file ")
		os.Exit(1)
	}

	for i, arg := range os.Args[1:] {
		fmt.Println(i+1, "file ", arg)

		hashFunc(arg)

	}
}
