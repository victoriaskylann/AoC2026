# AoC2026

Daily coding challenges in Go.

## Layout

```
dayNN/
  main.go        # part1 / part2 solutions
  main_test.go   # tests against the puzzle's example input
  input.txt      # your puzzle input (git-ignored)
internal/input/  # shared helpers: Read, Lines, Blocks, Ints, Atoi, Grid
template/        # copied when starting a new day
scripts/newday.sh
```

## Usage

```sh
make new DAY=1                 # scaffold day01/
make test DAY=1                # run the example tests
make run DAY=1                 # solve using day01/input.txt
make run DAY=1 INPUT=other.txt # solve using a different file
```

Without make: `go run ./day01 [path/to/input]` and `go test ./day01`.

go.mod # module aoc2026
internal/input/ # shared parsing helpers
template/ # main.go + main_test.go, copied for each new day
scripts/newday.sh # creates dayNN/ from the template
Makefile, README.md, .gitignore
day01/ # main.go, main_test.go, input.txt

Daily routine:
make new DAY=2 # creates day02/ with an empty input.txt

# paste your puzzle input into day02/input.txt

# paste the puzzle's example into `example` in main_test.go and set the expected answers

make test DAY=2 # checks your solution against the example
make run DAY=2 # prints Part 1 and Part 2 for your real input
make run DAY=2 INPUT=path/to/other.txt # use a different input file

Without make, you can use go run ./day02 and go test ./day02.
