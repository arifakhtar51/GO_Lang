package main

import "time"

func main() {
	switch time.Now().Weekday() {
	case time.Saturday, time.Sunday:
		print("fun day")
	default:
		print("work day")
	}
}
