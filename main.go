package main

import "fmt"


type TeamStats struct {
	Twopointer_Rate float64
	Threepointer_Rate float64
	Twopointer_Percentage float64
	Threepointer_Percentage float64
	Rebound_Percentage float64
	Steal_Percentage float64
	Block_Percentage float64
}

func main() {
	take_input()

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
		Twopointer_Rate: twopoint_rate,
		Threepointer_Rate: threepoint_rate,
		Twopointer_Percentage: twopointer_percentage,
		Threepointer_Percentage: threepointer_percentage,
		Rebound_Percentage: rebound_percentage,
		Steal_Percentage: steal_percentage,
		Block_Percentage: block_percentage,
	}
}

func take_input() TeamStats{
	var twopoint_rate, threepoint_rate, twopointer_percentage, threepointer_percentage, rebound_percentage, steal_percentage, block_percentage float64

	fmt.Println("Enter stats in order:")
	fmt.Print("Two-pointer rate: ")
	fmt.Scanln(&twopoint_rate)
	fmt.Print("Three-pointer rate: ")
	fmt.Scanln(&threepoint_rate)
	fmt.Print("Two-pointer percentage: ")
	fmt.Scanln(&twopointer_percentage)
	fmt.Print("Three-pointer percentage: ")
	fmt.Scanln(&threepointer_percentage)
	fmt.Print("Rebound percentage: ")
	fmt.Scanln(&rebound_percentage)
	fmt.Print("Steal percentage: ")
	fmt.Scanln(&steal_percentage)
	fmt.Print("Block percentage: ")
	fmt.Scanln(&block_percentage)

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