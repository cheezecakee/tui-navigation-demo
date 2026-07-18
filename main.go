package main

import (
	"fmt"
	"os"

	"golang.org/x/term"
)

func main() {
	running := true

	// This defines the row and col position of the cursor
	cursor := [2]int{0, 0}

	// 2d array representing the menu, each slice represents a row
	menu := [][]string{
		{
			"New Game",
			"Load Game",
			"Multiplayer",
		},
		{
			"Settings",
			// "Controls",
			"Credits",
		},
		{
			"Quit",
			// "Help",
			// "About",
		},
	}

	// Set terminal state to `raw mode` and save previous state
	oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		panic(err)
	}
	defer term.Restore(int(os.Stdin.Fd()), oldState)

	for running {
		// Height tracks the lowest row reachable per column, for down-movement bounds
		height := make([]int, 0)

		// Hide terminal cursor while app is running
		fmt.Print("\033[?25l")
		defer fmt.Print("\033[?25h")

		// Render loop for the menu
		for i, row := range menu {
			for n, option := range row {
				// Calculate the height bound and save it
				if n >= len(height) {
					height = append(height, i)
				} else {
					height[n] = i
				}

				// Compare cursor position to option position
				// and render
				if i == cursor[1] && n == cursor[0] {
					fmt.Printf("[%s] ", option)
				} else {
					fmt.Printf(" %s  ", option)
				}
				// Erase any stale strings from the previous loop
				fmt.Print("\033[K")
			}

			// Move cursor back to the start of line
			fmt.Print("\r")

			// Only create a new line once for each row
			if i < len(menu)-1 {
				fmt.Print("\n")
			}
		}

		// After rendering, move the cursor up to start of the
		// rendered list
		fmt.Printf("\033[%dA\r", len(menu)-1)

		// Create a slice to hold the a single keystroke ASCII
		b := make([]byte, 1)
		_, err = os.Stdin.Read(b)
		if err != nil {
			panic(err)
		}

		// detect key press
		switch b[0] {
		case 113: // Press `q` to quit
			fmt.Printf("\033[%dB", len(menu))
			fmt.Print("\n\rExiting...\r\n")
			// set running to false and skip the rest of the loop
			running = false
			continue
		case 104: // Press `h` to move left
			if cursor[0] > 0 {
				cursor[0]--
			}
		case 108: // Press `l` to move right
			if cursor[0] < len(menu[cursor[1]])-1 {
				cursor[0]++
			}
		case 106: // Press `j` to move down
			if cursor[1] < height[cursor[0]] {
				cursor[1]++
			}
		case 107: // Press `k` to move up
			if cursor[1] > 0 {
				cursor[1]--
			}
		}
	}
}
