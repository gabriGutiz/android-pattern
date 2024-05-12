from .exceptions import *
from ._utils import bresenham_line


class Pattern:

    def __init__(self, dim: int = 3):
        self._ended = False
        self._accessed_points = []
        self._pattern = []

        self._dim = dim
        self._grid_len = self._dim*2 - 1
        self._grid = [[]]
        self._start_grid()


    def _start_grid(self) -> None:
        self._grid = []
        for i in range(self._dim):
            row = [j + (i * self._dim) for j in range(1, self._dim+1)]

            # add zero between all elements of row
            self._grid.append([x for pair in zip(row, [0] * (len(row) - 1)) for x in pair] + [row[-1]])

        # add a list of zeros between all lists in self._grid
        zeros_row = [0 for _ in range(self._grid_len)]
        self._grid = [item for sublist in zip(self._grid, [zeros_row.copy()] * (len(self._grid) - 1)) for item in sublist] + [self._grid[-1]]


    def _position_is_valid(self, position: int) -> bool:
        return position >= 1 and position <= self._dim**2


    def _append_position(self, position) -> None:
        self._accessed_points.append(position)
        self._pattern.append(position)


    def _get_coordinates(self, position: int) -> tuple[int, int]:
        for i in range(self._grid_len):
            for j in range(self._grid_len):
                if self._grid[i][j] == position:
                    return (i, j)
        raise InvalidPositionException()


    def _intersections(self, position: int) -> list[int] | None:
        if not self._pattern:
            return None

        x0, y0 = self._get_coordinates(self._pattern[-1])
        x1, y1 = self._get_coordinates(position)

        intersections = bresenham_line(x0, y0, x1, y1)
        result = []
        for x, y in intersections:
            val = self._grid[x][y]
            if val != 0 and (x, y) != (x0, y0) and (x, y) != (x1, y1):
                if 0 <= x < len(self._grid) and 0 <= y < len(self._grid[0]):
                    result.append(val)
        return result

        
    def ended(self) -> bool:
        if self._ended:
            return self._ended

        not_visited = [i for i in range(1, 10) if i not in self._accessed_points]
        self._ended = len(not_visited) == 0
        return self._ended


    def add_position(self, position: int) -> None:
        if self.ended():
            raise PatternEndedException()
        if not self._position_is_valid(position):
            raise InvalidPositionException()
        if position in self._accessed_points:
            raise PatternException('Position already accessed')

        intersections = self._intersections(position)
        if intersections:
            [self._append_position(intsect) for intsect in intersections if intsect not in self._accessed_points]

        self._append_position(position)


    def get_pattern(self) -> list[int]:
        return self._pattern


    def end(self) -> bool:
        if not self._pattern:
            return False

        self._ended = True
        return True
