// This is just a simple type to hold x and y coordinates
export type Point = [number, number];

export class Kata {
    public hello(name: string): string {
        return `Hello ${name}`;
    }

    public loadMap(filename: string): Array<Array<string>> {
        const fs = require('fs');
        const data = fs.readFileSync(filename, 'utf8');
        return data.split('\n').map((line: string) => line.split(''));
    }

    public findShortestPath(cornMaze: Array<Array<string>>): Array<Point> {
        const rows = cornMaze.length;
        const cols = cornMaze[0].length;
        
        // Find start and end positions
        let start: Point | null = null;
        let end: Point | null = null;
        
        for (let row = 0; row < rows; row++) {
            for (let col = 0; col < cols; col++) {
                if (cornMaze[row][col] === 'S') {
                    start = [row, col];
                } else if (cornMaze[row][col] === 'E') {
                    end = [row, col];
                }
            }
        }
        
        if (!start || !end) {
            return [];
        }
        
        // BFS to find shortest path
        const queue: Array<{ point: Point; path: Array<Point> }> = [{ point: start, path: [start] }];
        const visited = new Set<string>();
        visited.add(`${start[0]},${start[1]}`);
        
        const directions: Array<Point> = [[-1, 0], [1, 0], [0, -1], [0, 1]]; // up, down, left, right
        
        while (queue.length > 0) {
            const { point, path } = queue.shift()!;
            const [row, col] = point;
            
            // Check if we reached the end
            if (row === end[0] && col === end[1]) {
                return path;
            }
            
            // Explore neighbors
            for (const [dRow, dCol] of directions) {
                const newRow = row + dRow;
                const newCol = col + dCol;
                const newPoint: Point = [newRow, newCol];
                const key = `${newRow},${newCol}`;
                
                // Check bounds and if cell is walkable and not visited
                if (newRow >= 0 && newRow < rows && 
                    newCol >= 0 && newCol < cols && 
                    !visited.has(key) && 
                    (cornMaze[newRow][newCol] === '.' || cornMaze[newRow][newCol] === 'E')) {
                    
                    visited.add(key);
                    queue.push({ point: newPoint, path: [...path, newPoint] });
                }
            }
        }
        
        return []; // No path found
    }
}
