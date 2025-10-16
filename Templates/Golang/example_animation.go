package main

import (
	"fmt"
	"time"
)

// Example demonstrating the animated BFS maze solver
func exampleAnimationUsage() {
	kata := &Kata{}
	
	fmt.Println("🎃 BFS Animation Examples 🎃")
	fmt.Println()
	
	// Load a maze
	maze := kata.LoadMap("../../cornmaze-small.txt")
	
	// Example 1: Fast animation
	fmt.Println("Example 1: Fast Animation (50ms delay)")
	fmt.Println("Press Enter to continue...")
	fmt.Scanln()
	
	path1 := kata.FindShortestPathAnimated(maze, 50*time.Millisecond)
	fmt.Printf("Found path with %d steps\n", len(path1))
	fmt.Println()
	
	time.Sleep(2 * time.Second)
	
	// Example 2: Slow animation for detailed viewing
	fmt.Println("Example 2: Slow Animation (300ms delay)")
	fmt.Println("Press Enter to continue...")
	fmt.Scanln()
	
	path2 := kata.FindShortestPathAnimated(maze, 300*time.Millisecond)
	fmt.Printf("Found path with %d steps\n", len(path2))
	fmt.Println()
	
	time.Sleep(2 * time.Second)
	
	// Example 3: Using the convenience method
	fmt.Println("Example 3: Default Animation Speed")
	fmt.Println("Press Enter to continue...")
	fmt.Scanln()
	
	path3 := kata.FindShortestPathWithDefaultAnimation(maze)
	fmt.Printf("Found path with %d steps\n", len(path3))
	fmt.Println()
	
	// Compare with non-animated version
	pathRegular := kata.FindShortestPath(maze)
	fmt.Printf("Regular BFS found same path: %v\n", len(path1) == len(pathRegular))
	fmt.Println("All paths are identical:", 
		len(path1) == len(path2) && 
		len(path2) == len(path3) && 
		len(path3) == len(pathRegular))
}

// Uncomment to run the animation examples
// func main() {
// 	exampleAnimationUsage()
// }
