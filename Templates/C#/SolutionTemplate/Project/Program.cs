using System;
using System.Collections.Generic;
using System.IO;
using System.Linq;

namespace Project
{
    // Simple Point record to hold x and y coordinates
    public record Point(int Row, int Col);

    public class Kata
    {
        public string Hello(string name)
        {
            return $"Hello {name}";
        }

        public char[][] LoadMap(string filename)
        {
            var lines = File.ReadAllLines(filename);
            return lines.Select(line => line.ToCharArray()).ToArray();
        }

        public List<Point> FindShortestPath(char[][] cornMaze)
        {
            int rows = cornMaze.Length;
            int cols = cornMaze[0].Length;

            // Find start and end positions
            Point? start = null;
            Point? end = null;

            for (int row = 0; row < rows; row++)
            {
                for (int col = 0; col < cols; col++)
                {
                    if (cornMaze[row][col] == 'S')
                        start = new Point(row, col);
                    else if (cornMaze[row][col] == 'E')
                        end = new Point(row, col);
                }
            }

            if (start == null || end == null)
                return new List<Point>();

            // BFS to find shortest path
            var queue = new Queue<PathNode>();
            var visited = new HashSet<string>();

            var initialPath = new List<Point> { start };
            queue.Enqueue(new PathNode(start, initialPath));
            visited.Add($"{start.Row},{start.Col}");

            // Directions: up, down, left, right
            var directions = new int[,] { { -1, 0 }, { 1, 0 }, { 0, -1 }, { 0, 1 } };

            while (queue.Count > 0)
            {
                var current = queue.Dequeue();
                var point = current.Point;
                var path = current.Path;

                // Check if we reached the end
                if (point.Row == end.Row && point.Col == end.Col)
                    return path;

                // Explore neighbors
                for (int i = 0; i < directions.GetLength(0); i++)
                {
                    int newRow = point.Row + directions[i, 0];
                    int newCol = point.Col + directions[i, 1];
                    var newPoint = new Point(newRow, newCol);
                    string key = $"{newRow},{newCol}";

                    // Check bounds and if cell is walkable and not visited
                    if (newRow >= 0 && newRow < rows &&
                        newCol >= 0 && newCol < cols &&
                        !visited.Contains(key) &&
                        (cornMaze[newRow][newCol] == '.' || cornMaze[newRow][newCol] == 'E'))
                    {
                        visited.Add(key);
                        var newPath = new List<Point>(path) { newPoint };
                        queue.Enqueue(new PathNode(newPoint, newPath));
                    }
                }
            }

            return new List<Point>(); // No path found
        }

        // Helper record for BFS
        private record PathNode(Point Point, List<Point> Path);
    }

    class Program
    {
        static void Main(string[] args)
        {
            var kata = new Kata();
            Console.WriteLine(kata.Hello("World"));
        }
    }
}
