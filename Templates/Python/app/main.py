import time
import os
from collections import deque

# ─────────────────────────────
# Maze file example (save as maze.txt):
#
# ###########
# #S  #    E#
# # # # # ###
# # #   #   #
# ###########
# ─────────────────────────────

def load_maze(filename):
    with open(filename, "r") as f:
        lines = [list(line.rstrip("\n")) for line in f]
    return lines

def find_symbol(maze, symbol):
    for r, row in enumerate(maze):
        for c, val in enumerate(row):
            if val == symbol:
                return (r, c)
    return None

DIRS = [(0,1), (1,0), (0,-1), (-1,0)]  # right, down, left, up

def get_neighbors(cell, maze):
    r, c = cell
    neighbors = []
    for dr, dc in DIRS:
        nr, nc = r + dr, c + dc
        if 0 <= nr < len(maze) and 0 <= nc < len(maze[0]):
            if maze[nr][nc] != '#':
                neighbors.append((nr, nc))
    return neighbors

def visualize(maze, visited, frontier, start, end, current=None, path_so_far=None, message=None):
    #os.system('cls' if os.name == 'nt' else 'clear')

    # Draw maze
    for r, row in enumerate(maze):
        for c, val in enumerate(row):
            pos = (r, c)
            if pos == start:
                print("S", end="")
            elif pos == end:
                print("E", end="")
            elif path_so_far and pos in path_so_far:
                print("*", end="")   # show evolving path
            elif pos == current:
                print("C", end="")   # current node
            elif pos in frontier:
                print("F", end="")
            elif pos in visited:
                print(".", end="")
            else:
                print(val, end="")
        print()

    # Show state info below the maze
    print("\nCurrent:", current)
    print("Path length:", len(path_so_far) if path_so_far else 0)
    print("Path so far:", path_so_far)
    print("Visited:", len(visited), "cells")
    print("Visited set:", sorted(visited))
    if message:
        print(message)

    time.sleep(0.6)  # slower so you can watch the updates clearly


def solve_maze(maze, start, end):
    queue = deque([(start, [start])])
    visited = set([start])

    while queue:
        current, path = queue.popleft()
        visualize(maze, visited, [pos for pos, _ in queue], start, end, current, path)

        if current == end:
            visualize(maze, visited, queue, start, end, current, path, message="End reached!")
            print_summary(maze, path, visited, start, end)
            return path

        for neighbor in get_neighbors(current, maze):
            if neighbor not in visited:
                visited.add(neighbor)
                queue.append((neighbor, path + [neighbor]))

    visualize(maze, visited, [], start, end, message="No path found.")
    return None

def print_summary(maze, path, visited, start, end):
    """Prints the final maze with the full path and visited cells marked."""
    print("\nFinal Maze State:")
    for r, row in enumerate(maze):
        for c, val in enumerate(row):
            pos = (r, c)
            if pos == start:
                print("S", end="")
            elif pos == end:
                print("E", end="")
            elif path and pos in path:
                print("*", end="")   # final path
            elif pos in visited:
                print(".", end="")   # visited but not part of path
            else:
                print(val, end="")
        print()

    print("\nVisited cells:", len(visited))
    print("Path length:", len(path) if path else 0)
    print("Path coordinates:", path)



def main():
    filename = input("Enter maze filename (e.g., maze.txt): ").strip()
    maze = load_maze('../../../' + filename)
    start = find_symbol(maze, 'S')
    end = find_symbol(maze, 'E')

    if not start or not end:
        print("Maze must contain both S (start) and E (end).")
        return

    path = solve_maze(maze, start, end)
    print("\nPath:", path)

if __name__ == "__main__":
    main()
