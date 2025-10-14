import java.io.IOException;
import java.nio.file.Files;
import java.nio.file.Paths;
import java.util.ArrayList;
import java.util.HashSet;
import java.util.LinkedList;
import java.util.List;
import java.util.Queue;
import java.util.Set;

// Point class moved to Point.java

public class Kata {
    public String hello(String name) {
        return String.format("Hello %s", name);
    }
    
    public char[][] loadMap(String filename) throws IOException {
        List<String> lines = Files.readAllLines(Paths.get(filename));
        char[][] map = new char[lines.size()][];
        
        for (int i = 0; i < lines.size(); i++) {
            map[i] = lines.get(i).toCharArray();
        }
        
        return map;
    }
    
    public List<Point> findShortestPath(char[][] cornMaze) {
        int rows = cornMaze.length;
        int cols = cornMaze[0].length;
        
        // Find start and end positions
        Point start = null;
        Point end = null;
        
        for (int row = 0; row < rows; row++) {
            for (int col = 0; col < cols; col++) {
                if (cornMaze[row][col] == 'S') {
                    start = new Point(row, col);
                } else if (cornMaze[row][col] == 'E') {
                    end = new Point(row, col);
                }
            }
        }
        
        if (start == null || end == null) {
            return new ArrayList<>();
        }
        
        // BFS to find shortest path
        Queue<PathNode> queue = new LinkedList<>();
        Set<String> visited = new HashSet<>();
        
        List<Point> initialPath = new ArrayList<>();
        initialPath.add(start);
        queue.offer(new PathNode(start, initialPath));
        visited.add(start.row + "," + start.col);
        
        // Directions: up, down, left, right
        int[][] directions = {{-1, 0}, {1, 0}, {0, -1}, {0, 1}};
        
        while (!queue.isEmpty()) {
            PathNode current = queue.poll();
            Point point = current.point;
            List<Point> path = current.path;
            
            // Check if we reached the end
            if (point.row == end.row && point.col == end.col) {
                return path;
            }
            
            // Explore neighbors
            for (int[] dir : directions) {
                int newRow = point.row + dir[0];
                int newCol = point.col + dir[1];
                Point newPoint = new Point(newRow, newCol);
                String key = newRow + "," + newCol;
                
                // Check bounds and if cell is walkable and not visited
                if (newRow >= 0 && newRow < rows && 
                    newCol >= 0 && newCol < cols && 
                    !visited.contains(key) && 
                    (cornMaze[newRow][newCol] == '.' || cornMaze[newRow][newCol] == 'E')) {
                    
                    visited.add(key);
                    List<Point> newPath = new ArrayList<>(path);
                    newPath.add(newPoint);
                    queue.offer(new PathNode(newPoint, newPath));
                }
            }
        }
        
        return new ArrayList<>(); // No path found
    }
    
    // Helper class for BFS
    private static class PathNode {
        public final Point point;
        public final List<Point> path;
        
        public PathNode(Point point, List<Point> path) {
            this.point = point;
            this.path = path;
        }
    }
}
