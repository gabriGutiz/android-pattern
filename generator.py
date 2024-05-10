from Pattern import Pattern
from Pattern.exceptions import *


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


def generate(path: str = './patterns.txt', dim: int = 3):
    with open(path, 'w', encoding='utf-8') as file:
        for i in range(1, dim**2 + 1):
            positions = [j for j in range(1, dim**2 + 1) if j != i]
            patterns_lst = patterns([i], positions)

            results_lst = []
            for p in patterns_lst:
                patt = get_pattern(p, dim)
                if not patt:
                    continue

                p = [str(i) for i in patt.get_pattern()]
                str_patt = '-'.join(p)

                if str_patt in results_lst:
                    continue

                results_lst.append(str_patt)
                file.write(str_patt + '\n')



if __name__ == '__main__':
    generate()

