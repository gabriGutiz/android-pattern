from Pattern import Pattern
from Pattern.exceptions import PatternException, PatternEndedException, InvalidPositionException


def main():
    pattern = Pattern()
    print('Use \'e\' to end')

    while True:
        position = input('Position: ')

        if position == 'e':
            pattern.end()
            print(f'Pattern ended: {pattern.get_pattern()}')
            break

        if not position.isdecimal():
            print('Position must be and integer! Try again!\n')
            continue

        position = int(position)

        try:
            pattern.add_position(position)
        except PatternEndedException as ex:
            print(ex.message)
            break
        except InvalidPositionException as ex:
            print(f'{ex.message}! Try again!\n')
        except PatternException as ex:
            print(f'{ex.message}! Try again!\n')

        if pattern.ended():
            print(f'Pattern ended: {pattern.get_pattern()}')
            break


if __name__ == '__main__':
    main()
