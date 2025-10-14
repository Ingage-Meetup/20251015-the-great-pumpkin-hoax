from collections import deque
from typing import List, Tuple, Optional

# Type alias for coordinates (row, col)
Point = Tuple[int, int]

class Kata:
    def hello(self, name: str) -> str:
        return f"Hello {name}"
    
    def load_map(self, filename: str) -> List[List[str]]:
        """Load maze from file and return as 2D array of characters."""
        with open(filename, 'r') as file:
            lines = file.readlines()
        return [list(line.strip()) for line in lines if line.strip()]
    
    def find_shortest_path(self, corn_maze: List[List[str]]) -> List[Point]:
        """Find the shortest path through the corn maze using BFS."""
        if not corn_maze or not corn_maze[0]:
            return []
            
        rows = len(corn_maze)
        cols = len(corn_maze[0])
        
        # Find start and end positions
        start: Optional[Point] = None
        end: Optional[Point] = None
        
        for row in range(rows):
            for col in range(cols):
                if corn_maze[row][col] == 'S':
                    start = (row, col)
                elif corn_maze[row][col] == 'E':
                    end = (row, col)
        
        if start is None or end is None:
            return []
        
        # BFS to find shortest path
        queue = deque([(start, [start])])
        visited = {f"{start[0]},{start[1]}"}
        
        # Directions: up, down, left, right
        directions = [(-1, 0), (1, 0), (0, -1), (0, 1)]
        
        while queue:
            (row, col), path = queue.popleft()
            
            # Check if we reached the end
            if (row, col) == end:
                return path
            
            # Explore neighbors
            for d_row, d_col in directions:
                new_row = row + d_row
                new_col = col + d_col
                new_point = (new_row, new_col)
                key = f"{new_row},{new_col}"
                
                # Check bounds and if cell is walkable and not visited
                if (0 <= new_row < rows and 
                    0 <= new_col < cols and 
                    key not in visited and 
                    corn_maze[new_row][new_col] in ['.', 'E']):
                    
                    visited.add(key)
                    new_path = path + [new_point]
                    queue.append((new_point, new_path))
        
        return []  # No path found


def main():
    kata = Kata()
    print(kata.hello("World"))


if __name__ == "__main__":
    main()