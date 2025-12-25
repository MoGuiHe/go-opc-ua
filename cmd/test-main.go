package main

import (
	"fmt"
	"os"
	"time"
)

func init() {
	fmt.Println("TEST: init() called")
}

func main() {
	fmt.Println("TEST: main() started")
	fmt.Fprintf(os.Stdout, "TEST: Writing to stdout\n")
	fmt.Fprintf(os.Stderr, "TEST: Writing to stderr\n")

	fmt.Println("TEST: Sleeping for 5 seconds...")
	time.Sleep(5 * time.Second)

	fmt.Println("TEST: Done!")
}
