# Go Implementation

This is the Go implementation of the corn maze pathfinding kata.

## Files

- `kata.go` - Main implementation with the Kata struct and methods
- `kata_test.go` - Unit tests for the implementation
- `go.mod` - Go module file

## Running the Tests

```bash
go test -v
```

## Implementation Details

The Go version closely mirrors the TypeScript implementation:

- `Point` type represents coordinates as `[row, column]`
- `Kata` struct contains the methods
- `Hello()` method returns a greeting
- `LoadMap()` reads maze files into a 2D string array
- `FindShortestPath()` uses BFS algorithm to find the shortest path

The BFS algorithm:
1. Finds start (S) and end (E) positions
2. Uses a queue to explore paths breadth-first
3. Tracks visited positions to avoid cycles
4. Returns the first complete path found (guaranteed shortest)

## Animated BFS Visualization 🎃

This implementation includes an animated console visualization that shows the BFS algorithm in action:

### Available Methods:
- `FindShortestPathAnimated(maze [][]string, speed time.Duration)` - BFS with custom animation speed
- `FindShortestPathWithDefaultAnimation(maze [][]string)` - BFS with default 200ms speed
- `DemoAnimation(mazeFile string)` - Complete demo with maze loading

### Animation Legend:
- `S` = Start position
- `E` = End position  
- `#` = Wall
- `.` = Unexplored walkable space
- `▓` = Currently in BFS queue (being explored)
- `░` = Already explored
- `★` = Final optimal path

### Running the Animation:

```go
// Basic usage
kata := &Kata{}
maze := kata.LoadMap("../../cornmaze-small.txt")
path := kata.FindShortestPathAnimated(maze, 150*time.Millisecond)

// Or run the complete demo
kata.DemoAnimation("../../cornmaze-small.txt")
```

### Example Usage in main():

Uncomment the main function in `kata.go` to see a demo:

```go
func main() {
    kata := &Kata{}
    kata.DemoAnimation("../../cornmaze-small.txt")
}
```

Then run:
```bash
go run kata.go
```

The animation will show:
1. The BFS queue expanding from the start position
2. Explored cells marked as the algorithm progresses  
3. The final optimal path highlighted when found
4. Real-time statistics of explored vs queued cells

## Key Differences from TypeScript

- Uses Go slices instead of arrays
- Manual memory management for queue operations
- Go's strong typing requires explicit type conversions
- Uses `reflect.DeepEqual` for comparing slices in tests
- ANSI escape codes for terminal screen clearing and animation