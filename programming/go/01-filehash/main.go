package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
)

func hashFunc(argum string) (string, error) {

	file, err := os.Open(argum)
	if err != nil {
		//fmt.Fprintln(os.Stderr, err)
		return "", err

	}

	defer func() {
		err = errors.Join(err, file.Close())
	}()

	hash := sha256.New()

	if _, err = io.Copy(hash, file); err != nil {
		//	fmt.Fprintln(os.Stderr, err)
		return "", err
	}

	sum := hash.Sum(nil)

	stringForReturn := string(sum)

	//fmt.Printf("%x\n", stringForReturn)

	return stringForReturn, err

}

func main() {

	if len(os.Args) < 2 {
		fmt.Println("error: select atleast 1 file ")
		os.Exit(1)
	}

	for i, arg := range os.Args[1:] {
		fmt.Print(i+1, " file: ", arg, " | hash: ")
		hash, err := hashFunc(arg)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
		fmt.Printf("%x\n", hash)
	}

}
