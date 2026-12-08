package main

import (
	"fmt"
)

// const (
// 	passwordStart  int    = 1345
// 	passwordLength int    = 16
// )

// var seed = []rune("jshtfdmc")

const (
	passwordStart  int = 60
	passwordLength int = 8
)

var seed = []rune("123456789")

func main() {
	n := 1
	for len(seed) < passwordStart+passwordLength {
		rev := reverse(string(seed[n-1 : 2*n-1]))

		seed = append(seed, []rune(rev)...)

		fmt.Printf("n = %d\t| %s\n", n, rev)

		n++
	}

	fmt.Printf("password: %s\n", string(seed[passwordStart-1:passwordStart-1+passwordLength]))
}

func reverse(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}

	return string(runes)
}
