// This is just a simple type to hold row and column coordinates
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
        let solution = new Array<Point>();
        // code to find start (S) and end (E) points
        let start: Point | null = null;
        let end: Point | null = null;
        
        for (let r = 0; r < cornMaze.length; r++) {
            for (let c = 0; c < cornMaze[r].length; c++) {
                if (cornMaze[r][c] === 'S') {
                    start = [r, c];
                }
                if (cornMaze[r][c] === 'E') {
                    end = [r, c];
                }
            }
        }
        return solution; // No path found
    }
}
