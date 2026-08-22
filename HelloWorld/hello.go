package main

import "fmt"

// Describe Function
func Hello(name string) string {
	return fmt.Sprintf("Hello, %s", name)
}

// Describe function
func main() {
	fmt.Println(Hello("Chris"))
}
