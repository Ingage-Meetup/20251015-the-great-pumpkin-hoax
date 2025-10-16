package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"
)

// Point represents a coordinate pair [row, column]
type Point [2]int

// Kata struct holds our methods
type Kata struct{}

// Hello returns a greeting message with the specified name
func (k *Kata) Hello(name string) string {
	return "Hello " + name
}

// LoadMap reads a maze file and returns a 2D array of strings
func (k *Kata) LoadMap(filename string) [][]string {
	file, err := os.Open(filename)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	var maze [][]string
	scanner := bufio.NewScanner(file)
	
	for scanner.Scan() {
		line := scanner.Text()
		row := strings.Split(line, "")
		maze = append(maze, row)
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	return maze
}

// FindShortestPath uses BFS to find the shortest path through the maze
func (k *Kata) FindShortestPath(cornMaze [][]string) []Point {
	if len(cornMaze) == 0 || len(cornMaze[0]) == 0 {
		return []Point{}
	}

	rows := len(cornMaze)
	cols := len(cornMaze[0])

	// Find start and end positions
	var start, end *Point
	
	for row := 0; row < rows; row++ {
		for col := 0; col < cols; col++ {
			if cornMaze[row][col] == "S" {
				start = &Point{row, col}
			} else if cornMaze[row][col] == "E" {
				end = &Point{row, col}
			}
		}
	}

	if start == nil || end == nil {
		return []Point{}
	}

	// BFS queue item
	type queueItem struct {
		point Point
		path  []Point
	}

	// Initialize BFS
	queue := []queueItem{{point: *start, path: []Point{*start}}}
	visited := make(map[string]bool)
	visited[pointToString(*start)] = true

	// Directions: up, down, left, right
	directions := []Point{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		
		point := current.point
		path := current.path

		// Check if we reached the end
		if point[0] == end[0] && point[1] == end[1] {
			return path
		}

		// Explore neighbors
		for _, dir := range directions {
			newRow := point[0] + dir[0]
			newCol := point[1] + dir[1]
			newPoint := Point{newRow, newCol}
			key := pointToString(newPoint)

			// Check bounds and if cell is walkable and not visited
			if newRow >= 0 && newRow < rows &&
				newCol >= 0 && newCol < cols &&
				!visited[key] &&
				(cornMaze[newRow][newCol] == "." || cornMaze[newRow][newCol] == "E") {
				visited[key] = true
				newPath := make([]Point, len(path)+1)
				copy(newPath, path)
				newPath[len(path)] = newPoint
				queue = append(queue, queueItem{point: newPoint, path: newPath})
			}
		}
	}

	return []Point{} // No path found
}

// Helper function to convert Point to string for map keys
func pointToString(p Point) string {
	return fmt.Sprintf("%d,%d", p[0], p[1])
}

// FindShortestPathAnimated uses BFS to find the shortest path with console animation
func (k *Kata) FindShortestPathAnimated(cornMaze [][]string, animationSpeed time.Duration) []Point {
	if len(cornMaze) == 0 || len(cornMaze[0]) == 0 {
		return []Point{}
	}

	rows := len(cornMaze)
	cols := len(cornMaze[0])

	// Find start and end positions
	var start, end *Point
	
	for row := 0; row < rows; row++ {
		for col := 0; col < cols; col++ {
			if cornMaze[row][col] == "S" {
				start = &Point{row, col}
			} else if cornMaze[row][col] == "E" {
				end = &Point{row, col}
			}
		}
	}

	if start == nil || end == nil {
		return []Point{}
	}

	// BFS queue item
	type queueItem struct {
		point Point
		path  []Point
	}

	// Initialize BFS
	queue := []queueItem{{point: *start, path: []Point{*start}}}
	visited := make(map[string]bool)
	visited[pointToString(*start)] = true

	// Track exploration for animation
	explored := make(map[string]bool)
	currentQueue := make(map[string]bool)

	// Directions: up, down, left, right
	directions := []Point{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

	// Clear screen and show initial maze
	clearScreen()
	printMazeWithAnimation(cornMaze, explored, currentQueue, []Point{})
	time.Sleep(animationSpeed)

	for len(queue) > 0 {
		// Clear current queue markers for this iteration
		currentQueue = make(map[string]bool)
		
		// Mark current queue items
		for _, item := range queue {
			currentQueue[pointToString(item.point)] = true
		}

		// Show current state
		clearScreen()
		printMazeWithAnimation(cornMaze, explored, currentQueue, []Point{})
		time.Sleep(animationSpeed)

		current := queue[0]
		queue = queue[1:]
		
		point := current.point
		path := current.path

		// Mark as explored (no longer in queue)
		explored[pointToString(point)] = true
		delete(currentQueue, pointToString(point))

		// Check if we reached the end
		if point[0] == end[0] && point[1] == end[1] {
			// Show final path animation
			clearScreen()
			printMazeWithAnimation(cornMaze, explored, currentQueue, path)
			fmt.Println("\n🎉 Path found! Length:", len(path))
			return path
		}

		// Explore neighbors
		for _, dir := range directions {
			newRow := point[0] + dir[0]
			newCol := point[1] + dir[1]
			newPoint := Point{newRow, newCol}
			key := pointToString(newPoint)

			// Check bounds and if cell is walkable and not visited
			if newRow >= 0 && newRow < rows &&
				newCol >= 0 && newCol < cols &&
				!visited[key] &&
				(cornMaze[newRow][newCol] == "." || cornMaze[newRow][newCol] == "E") {

				visited[key] = true
				newPath := make([]Point, len(path)+1)
				copy(newPath, path)
				newPath[len(path)] = newPoint
				queue = append(queue, queueItem{point: newPoint, path: newPath})
			}
		}
	}

	// No path found
	clearScreen()
	printMazeWithAnimation(cornMaze, explored, currentQueue, []Point{})
	fmt.Println("\n❌ No path found!")
	return []Point{}
}

// clearScreen clears the terminal screen
func clearScreen() {
	fmt.Print("\033[2J\033[H")
}

// printMazeWithAnimation prints the maze with current BFS state
func printMazeWithAnimation(maze [][]string, explored, currentQueue map[string]bool, finalPath []Point) {
	// Convert final path to map for quick lookup
	pathMap := make(map[string]bool)
	for _, point := range finalPath {
		pathMap[pointToString(point)] = true
	}

	fmt.Println("🌽 BFS Maze Solver Animation 🎃")
	fmt.Println("Legend: S=Start, E=End, #=Wall, .=Path, ░=Explored, ▓=InQueue, ★=FinalPath")
	fmt.Println()

	for row := 0; row < len(maze); row++ {
		for col := 0; col < len(maze[row]); col++ {
			point := Point{row, col}
			key := pointToString(point)
			cell := maze[row][col]

			// Determine what to display based on state
			switch {
			case len(finalPath) > 0 && pathMap[key] && cell != "S" && cell != "E":
				// Final path (except start/end)
				fmt.Print("★")
			case cell == "S":
				// Start position
				fmt.Print("S")
			case cell == "E":
				// End position
				fmt.Print("E")
			case cell == "#":
				// Wall
				fmt.Print("#")
			case currentQueue[key]:
				// Currently in queue (being explored)
				fmt.Print("▓")
			case explored[key]:
				// Already explored
				fmt.Print("░")
			default:
				// Unexplored walkable space
				fmt.Print(".")
			}
		}
		fmt.Println()
	}
	
	if len(finalPath) == 0 {
		fmt.Printf("Explored: %d cells, Queue: %d cells\n", len(explored), len(currentQueue))
	}
}

// FindShortestPathWithDefaultAnimation uses BFS with default animation speed (200ms)
func (k *Kata) FindShortestPathWithDefaultAnimation(cornMaze [][]string) []Point {
	return k.FindShortestPathAnimated(cornMaze, 200*time.Millisecond)
}

// DemoAnimation runs a demonstration of the animated maze solver
func (k *Kata) DemoAnimation(mazeFile string) {
	fmt.Println("🎃 The Great Pumpkin Maze Solver 🎃")
	fmt.Println("Loading maze...")
	
	maze := k.LoadMap(mazeFile)
	
	fmt.Println("Starting animated BFS pathfinding...")
	fmt.Println("Press Ctrl+C to exit")
	time.Sleep(2 * time.Second)
	
	path := k.FindShortestPathAnimated(maze, 150*time.Millisecond)
	
	if len(path) > 0 {
		fmt.Printf("\n✅ Found path with %d steps!\n", len(path))
		fmt.Println("Path coordinates:", path)
	} else {
		fmt.Println("\n❌ No path found!")
	}
}

// Demo function to run the animated maze solver (uncomment to use)
func main() {
	kata := &Kata{}
	kata.DemoAnimation("../../cornmaze-large.txt")
}
