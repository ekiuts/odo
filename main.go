package main

import (
	"fmt"
	"strings"
)

func main() {
	welcome()
}

// Switch statement to direct the course of the program
func welcome() {
	for choice != "Q" {
		menu()
		switch choice {
		case "1":
			where := solicit("Enter the path of the top level folder: ")
			message("Converting images")
			compress(where)
		case "2":
			where := solicit("Enter the path of the top level folder: ")
			message("Converting images")
			decompress(where)
		case "Q":
			message("Exiting Program")
		case "V":
			version()
		default:
			warn("Bad input, please try again")
		}
	}
}

// Print a menu a available choices
func menu() {
	message("Main Menu")
	fmt.Println("\n1. Convert image to webp\n2. Convert image from webp\nQ. Quit")
	choice = strings.ToUpper(solicit("\nSelect a task to begin: "))
}

// Print a colourized error message
func warn(message string) {
	fmt.Println(yellowbg, message, reset)
}

// Provide and highlight informational messages
func message(message string) {
	fmt.Println(yellow)
	fmt.Println("**", reset, message, yellow, "**", reset)
}

// Print the build version of the program
func version() {
	fmt.Println(yellow+"Program", green+bv, reset)
}
