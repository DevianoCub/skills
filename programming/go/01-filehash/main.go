package main

import (
	"crypto/sha256"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
)

func hashFunc(argum string) (result string, err error) {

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

	stringForReturn := fmt.Sprintf("%x", sum)

	//fmt.Printf("%x\n", stringForReturn)

	return stringForReturn, err

}

func main() {

	var workers int
	flag.IntVar(&workers, "workers", 1, "number of concurrent workers")
	flag.Parse()
	fmt.Println("workers:", workers)

	files := flag.Args()
	if len(files) < 1 {
		fmt.Fprintln(os.Stderr, "error: select at least 1 file")
		os.Exit(1)
	}

	for i, arg := range files {
		fmt.Print(i+1, " file: ", arg, " | hash: ")
		hash, err := hashFunc(arg)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			continue
		}
		fmt.Printf("%s\n", hash)
	}

}
