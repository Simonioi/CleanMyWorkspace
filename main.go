package main

import (
	"fmt"

	"CleanMyWorkspace.md/Clean"

	"github.com/Mentor-Paris/CleanMyWorkspace"
)

func afficherSouk(souk *[][]*string) {
	for _, row := range *souk {
		fmt.Print("|")
		for _, item := range row {
			if item == nil {
				fmt.Print("nil|")
			} else {
				fmt.Printf("%s|", *item)
			}
		}
		fmt.Println()
	}
}

func main() {
	souk := CleanMyWorkspace.GenererateWorkSpace()

	fmt.Println("Le souk quand les b1 sont là :")
	afficherSouk(souk)

	souk = Clean.CleanWorkSpace(souk)

	fmt.Println("\nLe souk quand les b1 sont pas là :")
	afficherSouk(souk)
}
