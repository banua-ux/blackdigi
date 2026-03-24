package main

import (
	"fmt"
	"time"
)

func logInfo(message string, args ...interface{}) {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	if len(args) > 0 {
		fmt.Printf("[%s] %s\n", timestamp, fmt.Sprintf(message, args...))
	} else {
		fmt.Printf("[%s] %s\n", timestamp, message)
	}
}
