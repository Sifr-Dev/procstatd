// procstatd prototype entry point (the telemetry daemon).
package main

import (
	"fmt"
	"os"
)

func greet(name string) string { return "hello, " + name }

func main() {
	if len(os.Args) > 1 && os.Args[1] == "--version" {
		fmt.Println("procstatd 0.1.0-proto")
		return
	}
	if len(os.Args) > 1 {
		fmt.Println(greet(os.Args[1]))
		return
	}
	fmt.Println("procstatd: prototype ready")
}
