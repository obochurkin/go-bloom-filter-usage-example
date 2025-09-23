package main

import "github.com/willf/bloom"

func main() {
	filter := bloom.New(200000, 5)

	filter.Add([]byte("test"))

	if filter.Test([]byte("test")) {
		println("Found")
	} else {
		println("Not Found")
	}
}