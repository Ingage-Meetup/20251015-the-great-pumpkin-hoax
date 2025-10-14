import java.io.File
import java.util.*

// Using Kotlin's built-in Pair type for coordinates (row, col)
typealias Point = Pair<Int, Int>

class Kata {
    fun hello(name: String): String {
        return "Hello $name"
    }
    
    fun loadMap(filename: String): Array<CharArray> {
        val lines = File(filename).readLines()
        return lines.map { it.toCharArray() }.toTypedArray()
    }
    
    fun findShortestPath(cornMaze: Array<CharArray>): List<Point> {
        val rows = cornMaze.size
        val cols = cornMaze[0].size
        
        // Find start and end positions
        var start: Point? = null
        var end: Point? = null
        
        for (row in 0 until rows) {
            for (col in 0 until cols) {
                when (cornMaze[row][col]) {
                    'S' -> start = Point(row, col)
                    'E' -> end = Point(row, col)
                }
            }
        }
        
        if (start == null || end == null) {
            return emptyList()
        }
        
        // BFS to find shortest path
        val queue: Queue<PathNode> = LinkedList()
        val visited = mutableSetOf<String>()
        
        val initialPath = mutableListOf(start)
        queue.offer(PathNode(start, initialPath))
        visited.add("${start.first},${start.second}")
        
        // Directions: up, down, left, right
        val directions = listOf(
            Pair(-1, 0), Pair(1, 0), Pair(0, -1), Pair(0, 1)
        )
        
        while (queue.isNotEmpty()) {
            val current = queue.poll()
            val point = current.point
            val path = current.path
            
            // Check if we reached the end
            if (point.first == end.first && point.second == end.second) {
                return path
            }
            
            // Explore neighbors
            for ((dRow, dCol) in directions) {
                val newRow = point.first + dRow
                val newCol = point.second + dCol
                val newPoint = Point(newRow, newCol)
                val key = "$newRow,$newCol"
                
                // Check bounds and if cell is walkable and not visited
                if (newRow in 0 until rows && 
                    newCol in 0 until cols && 
                    key !in visited && 
                    (cornMaze[newRow][newCol] == '.' || cornMaze[newRow][newCol] == 'E')) {
                    
                    visited.add(key)
                    val newPath = path.toMutableList().apply { add(newPoint) }
                    queue.offer(PathNode(newPoint, newPath))
                }
            }
        }
        
        return emptyList() // No path found
    }
    
    // Helper data class for BFS
    private data class PathNode(
        val point: Point,
        val path: List<Point>
    )
}