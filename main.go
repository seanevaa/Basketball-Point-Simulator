package main

import "fmt"

type TeamStats struct {
	Twopointer_Rate         float64
	Threepointer_Rate       float64
	Twopointer_Percentage   float64
	Threepointer_Percentage float64
	Rebound_Percentage      float64
	Steal_Percentage        float64
	Block_Percentage        float64
}

func main() {
	inputted_team := take_input()
	fmt.Printf("Inputted Team Stats: %+v\n", inputted_team)

}

func create_team(
	twopoint_rate,
	threepoint_rate,
	twopointer_percentage,
	threepointer_percentage,
	rebound_percentage,
	steal_percentage,
	block_percentage float64,
) TeamStats {
	return TeamStats{
		Twopointer_Rate:         twopoint_rate,
		Threepointer_Rate:       threepoint_rate,
		Twopointer_Percentage:   twopointer_percentage,
		Threepointer_Percentage: threepointer_percentage,
		Rebound_Percentage:      rebound_percentage,
		Steal_Percentage:        steal_percentage,
		Block_Percentage:        block_percentage,
	}
}

func take_input() TeamStats {
	var twopoint_rate, threepoint_rate, twopointer_percentage, threepointer_percentage, rebound_percentage, steal_percentage, block_percentage float64

	fmt.Println("Enter stats in order:")
	fmt.Print("Two-pointer rate: ")
	fmt.Scan(&twopoint_rate)
	fmt.Print("Three-pointer rate: ")
	fmt.Scan(&threepoint_rate)
	fmt.Print("Two-pointer percentage: ")
	fmt.Scan(&twopointer_percentage)
	fmt.Print("Three-pointer percentage: ")
	fmt.Scan(&threepointer_percentage)
	fmt.Print("Rebound percentage: ")
	fmt.Scan(&rebound_percentage)
	fmt.Print("Steal percentage: ")
	fmt.Scan(&steal_percentage)
	fmt.Print("Block percentage: ")
	fmt.Scan(&block_percentage)

	return create_team(
		twopoint_rate,
		threepoint_rate,
		twopointer_percentage,
		threepointer_percentage,
		rebound_percentage,
		steal_percentage,
		block_percentage,
	)
}
