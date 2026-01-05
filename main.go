package main

import (
	"fmt"
	"math/rand"
	"os"
	"os/signal"
	"time"
)

// This is my first Go project, so it might be horrendous

const num_simulations = 100000
const recovery_rate = 0.25

var point_results = map[string]int{
	"Missed Shot":  0,
	"Twopointer":   2,
	"Threepointer": 3,
}

type TeamStats struct {
	Twopointer_Rate         float64
	Threepointer_Rate       float64
	Twopointer_Percentage   float64
	Threepointer_Percentage float64
	Rebound_Percentage      float64
	Stolen_Percentage       float64
	Blocked_Percentage      float64
}

type SimPossession struct {
	Points_Scored int
	End_Result    string
	Interactions  []string
}

type SimInteraction struct {
	Points     int
	Possession bool
	Result     string
}

type SimStats struct {
	Total_Possessions       int
	Points_Scored           int
	Points_Average          float64
	Twopointers             int
	Twopointers_Attempted   int
	Threepointers           int
	Threepointers_Attempted int
	TS                      float64
	Rebounds                int
	Rebounds_Attempted      int
	Turnovers               int
	Blocked_Shots           int
}

func main() {
	rand.Seed(time.Now().UnixNano())

	var all_possessions []SimPossession
	var sim_counter = 0

	inputted_team := take_input()
	fmt.Printf("Inputted Team Stats: %+v\n", inputted_team)

	for sim_counter < num_simulations {
		sim_result := simulate_possession(inputted_team)
		all_possessions = append(all_possessions, sim_result)

		sim_text := fmt.Sprintf("Simulation %d: Scored %d points due to (%s) \n", sim_counter, sim_result.Points_Scored, sim_result.End_Result)
		fmt.Print(sim_text)

		sim_counter += 1
	}
	var stats = SimStats{}

	for _, result := range all_possessions {
		stats.Points_Scored += result.Points_Scored
		stats.Total_Possessions += 1

		for _, interaction := range result.Interactions {
			switch interaction {
			case "Twopointer Made":
				stats.Twopointers++
				stats.Twopointers_Attempted++

			case "Twopointer Missed":
				stats.Twopointers_Attempted++

			case "Threepointer Made":
				stats.Threepointers++
				stats.Threepointers_Attempted++

			case "Threepointer Missed":
				stats.Threepointers_Attempted++

			case "Offensive Rebound":
				stats.Rebounds++
				stats.Rebounds_Attempted++

			case "Defensive Rebound":
				stats.Rebounds_Attempted++

			case "Turnover":
				stats.Turnovers++

			case "Blocked Shot":
				stats.Blocked_Shots++
			}
		}
	}
	stats.Points_Average = float64(stats.Points_Scored) / float64(stats.Total_Possessions)

	fmt.Printf("\n\nAfter %d simulations: \n", stats.Total_Possessions)
	fmt.Printf("Points Per Possession: %.2f \n", stats.Points_Average)
	fmt.Printf("2P FG: %d / %d (%.2f) \n", stats.Twopointers, stats.Twopointers_Attempted, float64(stats.Twopointers)/float64(stats.Twopointers_Attempted)*100.0)
	fmt.Printf("3P FG: %d / %d (%.2f)\n", stats.Threepointers, stats.Threepointers_Attempted, float64(stats.Threepointers)/float64(stats.Threepointers_Attempted)*100.0)
	fmt.Printf("Rebounds: %d / %d (%.2f)\n", stats.Rebounds, stats.Rebounds_Attempted, float64(stats.Rebounds)/float64(stats.Rebounds_Attempted)*100.0)
	fmt.Printf("Turnovers: %d / %d (%.2f)\n", stats.Turnovers, stats.Total_Possessions, float64(stats.Turnovers)/float64(stats.Total_Possessions)*100.0)
	fmt.Printf("Blocked Shots: %d / %d (%.2f)\n", stats.Blocked_Shots, stats.Total_Possessions, float64(stats.Blocked_Shots)/float64(stats.Total_Possessions)*100.0)

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt) // listen for Ctrl+C
	<-sig                            // wait here until user interrupts
}

func simulate_possession(team TeamStats) SimPossession {
	var current_interaction = SimInteraction{
		Points:     0,
		Possession: true,
		Result:     "Start possession",
	}

	var all_interactions []string

	for current_interaction.Possession == true {
		// Turnover / Block ordering
		current_interaction = simulate_turnover(team.Stolen_Percentage)
		if current_interaction.Possession == false {
			all_interactions = append(all_interactions, current_interaction.Result)
			break
		}

		current_interaction = simulate_blocked(team.Blocked_Percentage)
		if current_interaction.Possession == false {
			all_interactions = append(all_interactions, current_interaction.Result)
			break
		}

		// Shot selection
		if chance(team.Twopointer_Rate) {
			current_interaction = simulate_twopointer(team.Twopointer_Percentage)
			all_interactions = append(all_interactions, current_interaction.Result)
		} else {
			current_interaction = simulate_threepointer(team.Threepointer_Percentage)
			all_interactions = append(all_interactions, current_interaction.Result)
		}
		if current_interaction.Possession == false {
			break
		}

		// Rebound
		current_interaction = simulate_rebound(team.Rebound_Percentage)
		all_interactions = append(all_interactions, current_interaction.Result)

		// Essentially, if any of these return that possession is false, the loop will end (hopefully, probably)
	}

	var sim_result = SimPossession{
		Points_Scored: current_interaction.Points,
		End_Result:    current_interaction.Result,
		Interactions:  all_interactions,
	}
	return sim_result
}

func simulate_turnover(percentage float64) SimInteraction {
	if !chance(percentage) {
		return SimInteraction{0, true, "No Turnover"}
	}

	if chance(recovery_rate) {
		return SimInteraction{0, true, "Turnover Recovered"}
	} else {
		return SimInteraction{0, false, "Turnover"}
	}
}

func simulate_blocked(percentage float64) SimInteraction {
	if !chance(percentage) {
		return SimInteraction{0, true, "No Blocked Shot"}
	}
	if chance(recovery_rate) {
		return SimInteraction{0, true, "Blocked Shot Recovered"}
	}
	return SimInteraction{0, false, "Blocked Shot"}
}

func simulate_rebound(percentage float64) SimInteraction {
	if chance(percentage) {
		return SimInteraction{0, true, "Offensive Rebound"}
	} else {
		return SimInteraction{0, false, "Defensive Rebound"}
	}
}

func simulate_twopointer(percentage float64) SimInteraction {
	if chance(percentage) {
		return SimInteraction{point_results["Twopointer"], false, "Twopointer Made"}
	} else {
		return SimInteraction{point_results["Missed Shot"], true, "Twopointer Missed"}
	}
}

func simulate_threepointer(percentage float64) SimInteraction {
	if chance(percentage) {
		return SimInteraction{point_results["Threepointer"], false, "Threepointer Made"}
	} else {
		return SimInteraction{point_results["Missed Shot"], true, "Threepointer Missed"}
	}
}

func create_team(
	twopoint_rate,
	threepoint_rate,
	twopointer_percentage,
	threepointer_percentage,
	rebound_percentage,
	stolen_percentage,
	blocked_percentage float64,
) TeamStats {
	if twopoint_rate+threepoint_rate != 100.0 {
		panic("Error: Shot rates must add up to 100%")
	}

	if twopointer_percentage < 0.0 || twopointer_percentage > 100.0 ||
		threepointer_percentage < 0.0 || threepointer_percentage > 100.0 ||
		rebound_percentage < 0.0 || rebound_percentage > 100.0 ||
		stolen_percentage < 0.0 || stolen_percentage > 100.0 ||
		blocked_percentage < 0.0 || blocked_percentage > 100.0 {
		panic("Error: Percentages must be between 0% and 100%")
	}

	return TeamStats{
		Twopointer_Rate:         twopoint_rate,
		Threepointer_Rate:       threepoint_rate,
		Twopointer_Percentage:   twopointer_percentage,
		Threepointer_Percentage: threepointer_percentage,
		Rebound_Percentage:      rebound_percentage,
		Stolen_Percentage:       stolen_percentage,
		Blocked_Percentage:      blocked_percentage,
	}
}

func take_input() TeamStats {
	var twopoint_rate, threepoint_rate, twopointer_percentage, threepointer_percentage, rebound_percentage, stolen_percentage, blocked_percentage float64

	fmt.Println("\nSteal and block recovery rates are currently set to " + fmt.Sprint(recovery_rate*100) + "%")
	fmt.Println("In addition, steals are taken into consideration before blocked shots")
	fmt.Println("\n Enter stats in order:")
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
	fmt.Print("Stolen percentage: ")
	fmt.Scan(&stolen_percentage)
	fmt.Print("Blocked percentage: ")
	fmt.Scan(&blocked_percentage)

	return create_team(
		twopoint_rate,
		threepoint_rate,
		twopointer_percentage,
		threepointer_percentage,
		rebound_percentage,
		stolen_percentage,
		blocked_percentage,
	)
}

func chance(percent float64) bool {
	return rand.Float64() < percent/100.0
}
