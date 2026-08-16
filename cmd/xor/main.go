package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"xor"
)

func main() {
	key := ""
	decode := false
	args := os.Args[1:]
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "-key":
			if i+1 < len(args) {
				key = args[i+1]
				i++
			}
		case "-d":
			decode = true
		}
	}
	if key == "" {
		fmt.Fprintln(os.Stderr, "need -key")
		os.Exit(1)
	}
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	for sc.Scan() {
		line := sc.Text()
		if decode {
			out, err := xor.XORDecode(strings.TrimSpace(line), key)
			if err != nil {
				fmt.Fprintf(os.Stderr, "decode error: %v\n", err)
				continue
			}
			fmt.Println(out)
		} else {
			fmt.Println(xor.XOR(line, key))
		}
	}
}
