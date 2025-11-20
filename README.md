
# Android Pattern Experiment

A command line tool for generating android pattern passwords.

It all started with the thought "I need a symmetrical pattern password for my phone!".

Searched about it and, of course, found nothing (because it's just dumb and no one thought about this).

## What do I mean by symmetrical password?

My need was for a password that is mirrored horizontally.

This is an example:

![](https://github.com/gabriGutiz/android-pattern/blob/main/docs/h-mirrored-pattern.png)

But that is too simple for a password. What would be the hardest one?

And now here we are.

## Some fun facts

There are **389,112** possible combinations.

Combinations by number of connected dots:

| Number of dots | Number of combinations    |
|----------------|---------------------------|
| **4** dots     | **1,624** combinations    |
| **5** dots     | **7,152** combinations    |
| **6** dots     | **26,016** combinations   |
| **7** dots     | **72,912** combinations   |
| **8** dots     | **140,704** combinations  |
| **9** dots     | **140,704** combinations  |

## What the code does?

There are two functionalities:

- Generate all the possible combinations
- Find all the symmetrical combinations
    - Symmetrical can be horizontally, vertically, any of the two or both at the same time.

In both modes, the code can generate a simple image of the pattern.

The patterns will be printed on the stdout, one by line. To store it, just pipe it into a file.

The pattern format is:
```
1-2-3-4
1-2-3-4-5-6-7-8-9
```

The grid is numbered as following:
```
[ 1 ] [ 2 ] [ 3 ]
[ 4 ] [ 5 ] [ 6 ]
[ 7 ] [ 8 ] [ 9 ]
```

## How to run it?

I know no one will use this, so the effort of documenting doesn't worth it.

If you are interested, just read the flag declarations on the [main.go](https://github.com/gabriGutiz/android-pattern/blob/main/main.go) file.

## The result

A total of 192 symmetrical combinations were found. Half horizontal and half vertical.

The symmetrical patterns found are stored on the [symms/](https://github.com/gabriGutiz/android-pattern/blob/main/symms) folder.

The [symms-h.txt](https://github.com/gabriGutiz/android-pattern/blob/main/symms/symms-h.txt) file contains all the horizontally symmetrical patterns.

The horizontally symmetrical patterns images are on the [symms-h](https://github.com/gabriGutiz/android-pattern/blob/main/symms/symms-h) folder.

The [symms-v.txt](https://github.com/gabriGutiz/android-pattern/blob/main/symms/symms-v.txt) file contains all the vertically symmetrical patterns.

The vertically symmetrical patterns images are on the [symms-v](https://github.com/gabriGutiz/android-pattern/blob/main/symms/symms-v) folder.

