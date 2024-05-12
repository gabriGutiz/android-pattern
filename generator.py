import os

from Pattern import Pattern
from Pattern.exceptions import *
from Pattern._utils import bresenham_line
from draw_pattern import draw_pattern


def patterns(curr: list[int], positions: list[int]) -> list[list[int]]:
    if len(positions) == 1:
        return [curr + positions]

    results = []
    for pos in positions:
        results.append(curr + [pos])
        
        possibilities = patterns(curr + [pos], [j for j in positions if j != pos])
        [results.append(poss) for poss in possibilities]
    return results


def get_pattern(instructions: list[int], dim: int = 3) -> Pattern | None:
    patt = Pattern(dim)

    for position in instructions:
        try:
            patt.add_position(position)
        except:
            return None

    patt.end()
    return patt


def create_grid(dim: int = 3) -> list[list[int]]:
    grid = []
    for i in range(dim):
        row = [j + (i * dim) for j in range(1, dim+1)]

        new_row = []
        for k, elem in enumerate(row):
            new_row.append(elem)
            if k < len(row) - 1:
                new_row.extend([0 for _ in range(dim)])

        grid.append(new_row)
        zeros_row = [0 for _ in range(len(new_row))]

        if i != dim-1:
            [grid.append(zeros_row.copy()) for _ in range(dim)]

    return grid


def get_coordinates(position: int, grid: list[list[int]]) -> tuple[int, int]:
    for i in range(len(grid)):
        for j in range(len(grid[i])):
            if grid[i][j] == position:
                return (i, j)
    return (-1, -1)


def make_pattern(pattern: list[int], grid: list[list[int]]) -> list[list[int]]:
    positions_pattern = [get_coordinates(pos, grid) for pos in pattern] 
    for i in range(len(grid)):
        for j in range(len(grid[i])):
            grid[i][j] = 0

    for i in range(len(positions_pattern)-1):
        col0, row0 = positions_pattern[i]
        col1, row1 = positions_pattern[i + 1]
        intersections = bresenham_line(col0, row0, col1, row1)
        for row, col in intersections:
            grid[row][col] = 1
    return grid


def is_symmetric(pattern: list[int], dim: int = 3) -> bool:
    grid = create_grid(dim)
    grid = make_pattern(pattern, grid)

    for row in grid:
        test = row[:len(row)//2] + row[len(row)//2+1:]
        if test != test[::-1]:
            return False
    return True


def use_all_points(pattern: list[int], dim: int = 3) -> bool:
    for i in range(1, dim**2+1):
        if i not in pattern:
            return False
    return True


def generate(
        path: str = './patterns.txt',
        dim: int = 3,
        validate_symmetry: bool = True,
        symm_path: str = './symmetricals.txt',
        images_path: str = './symmetricals'
    ):

    if validate_symmetry and not os.path.exists(images_path):
        os.mkdir(images_path)

    symmetrics = []
    with open(path, 'w', encoding='utf-8') as file:
        for i in range(1, dim**2 + 1):
            positions = [j for j in range(1, dim**2 + 1) if j != i]
            patterns_lst = patterns([i], positions)

            result_lst = []
            for p in patterns_lst:
                patt = get_pattern(p, dim)
                if not patt:
                    continue

                p = [str(i) for i in patt.get_pattern()]
                str_patt = '-'.join(p)

                if str_patt in result_lst:
                    continue

                result_lst.append(str_patt)
                file.write(str_patt + '\n')

                if validate_symmetry and use_all_points(patt.get_pattern(), dim):
                    if is_symmetric(patt.get_pattern(), dim):
                        symmetrics.append(str_patt)
                        img = draw_pattern(patt.get_pattern(), dim)
                        img.save(f'{images_path}/{str_patt}.png', quality=100)

    if validate_symmetry and symmetrics:
        with open(symm_path, 'w', encoding='utf-8') as f:
            for s in symmetrics:
                f.write(s + '\n')


if __name__ == '__main__':
    generate()

