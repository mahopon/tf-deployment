package main

import (
	"fmt"
	"os"
)

func main() {
	config, err := loadLLMConfig()
	if err != nil {
		fmt.Fprintln(os.Stderr, "load LLM settings:", err)
		os.Exit(1)
	}
	cli(&CompatClient{config: config})
}
