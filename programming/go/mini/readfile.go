package main

import (
	"fmt"
	"os"
)

func main() {

	//	fmt.Println("this is cat command writen in go ")

	direc, err := os.ReadDir(".")

	if err != nil {
		fmt.Println(err)
	}

	fmt.Println(direc)

	file, err := os.ReadFile("text.txt")

	if err != nil {
		fmt.Println(err)
	}

	fmt.Println(string(file))

	fmt.Println("full slice:", os.Args)
	fmt.Println("program (Args[0]):", os.Args[0])
	if len(os.Args) > 1 {
		fmt.Println("user args (Args[1:]):", os.Args[1:])
	} else {
		fmt.Println("no user arguments (only program name)")
	}

}
