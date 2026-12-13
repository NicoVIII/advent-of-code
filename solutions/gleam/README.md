# README

To create a new day, run `just new <year> <day>`, it automatically uses the solutionbase and testbase libraries.
If your puzzle needs any extra packages (e.g. `splitter`), add them with `gleam add <package>` from inside the day folder.
To run a solution on an input, use `just run <year> <day> [<input_file>]`. Per default input_file is "puzzle".
To run tests, use `just test <year> <day>`.
