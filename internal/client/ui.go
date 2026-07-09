package client

import "fmt"

// terminal input/output (prompts, printing results)
func printResults(tallies map[string]int) {
	fmt.Println("\n----- Current results -----")

	for option, count := range tallies {
		fmt.Printf("%s: %d\n", option, count)
	}

	fmt.Print("\nVote (type an option): ")
}
