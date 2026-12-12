#!/usr/bin/env python3
"""This script runs the solution of each <year>/<day> folder for each of its input files
and compares the output to the expected output in the corresponding output file."""

import os
import subprocess
import sys
from typing import Final

ROC_DIR: Final = os.path.dirname(os.path.abspath(__file__))
DATA_DIR: Final = os.path.join(ROC_DIR, '..', '..', 'puzzle-data')


def run_test_for_file(folder: str, input_path: str) -> list[str] | None:
    """This function runs a test for a given input file"""
    output_path: Final = input_path.replace('-input.txt', '-output.txt')

    # Read out two lines from the output file into variables
    with open(output_path, 'r', encoding="utf8") as f:
        lines = f.readlines()
        # Assuming the first two lines are the ones we want
        expected_output1 = lines[0].strip()
        expected_output2 = lines[1].strip()

    # Run the solution with the input file and compare the output to the expected output
    # Roc hands '--' to the app as its first argument, the solutions read their path from the second
    result = subprocess.run(
        ['roc', 'main.roc', '--', input_path],
        capture_output=True,
        text=True,
        check=False,
        cwd=os.path.join(ROC_DIR, folder)
    )
    # Roc exits with 2 if the app ran successfully, but the compiler reported warnings
    if result.returncode not in (0, 2):
        return [f'Error: {result.returncode} {result.stdout} {result.stderr}']

    # Remove lines not starting with Part
    output_lines = [
        line for line in result.stdout.splitlines()
        if line.startswith('Part')
    ]
    if len(output_lines) < 1:
        return [
            'Error: Output does not match expected output - ',
            result.stdout + ' ' + result.stderr
        ]

    # Compare the output to the expected output
    errors: list[str] = []
    if expected_output1 != '-':
        output_line1 = output_lines[0].replace('Part1: ', '').strip()
        if output_line1 != expected_output1:
            errors.append(
                'Error: Output line 1 does not match expected output: ' +
                f'{output_line1} != {expected_output1}'
            )

    # Check if the second line is present
    if len(output_lines) == 2 and expected_output2 != '-':
        output_line2 = output_lines[-1].replace('Part2: ', '').strip()
        if output_line2 != expected_output2:
            errors.append(
                'Error: Output line 2 does not match expected output: ' +
                f'{output_line2} != {expected_output2}'
            )

    return errors if len(errors) > 0 else None


def run_tests_for_day(year: str, day: str) -> bool:
    """This function runs tests for the solution of a given day"""
    folder: Final = os.path.join(year, day)
    successful_runs = 0

    puzzle_dir: Final = os.path.join(DATA_DIR, year, 'puzzles', day)
    input_paths: Final = [
        os.path.join(puzzle_dir, f)
        for f in sorted(os.listdir(puzzle_dir))
        if f.endswith('-input.txt')
    ]
    # Get the number of input files
    num_inputs: Final = len(input_paths)
    for input_path in input_paths:
        result = run_test_for_file(folder, input_path)
        if result is not None:
            print(f'! Errors in {input_path}:')
            for error in result:
                print(f'- {error}')
        else:
            successful_runs += 1

    # Print the results
    print(
        f'Finished running tests in {folder}: {successful_runs}/{num_inputs} successful'
    )

    return successful_runs == num_inputs


def numbered_folders(path: str, digits: int) -> list[str]:
    """This function lists the subfolders named with the given number of digits"""
    return sorted(
        f for f in os.listdir(path)
        if len(f) == digits and f.isdigit() and os.path.isdir(os.path.join(path, f))
    )


def main() -> None:
    """Main function"""
    success = True
    days: Final = [
        (year, day)
        for year in numbered_folders(ROC_DIR, 4)
        for day in numbered_folders(os.path.join(ROC_DIR, year), 2)
    ]
    # Finding nothing means the layout changed, not that everything works
    if not days:
        print('No solutions found, expected them in <year>/<day>')
        sys.exit(1)

    for year, day in days:
        success = run_tests_for_day(year, day) and success

    if not success:
        print('Some tests failed')
        sys.exit(1)
    else:
        print('All tests passed')
        sys.exit(0)


if __name__ == '__main__':
    main()
