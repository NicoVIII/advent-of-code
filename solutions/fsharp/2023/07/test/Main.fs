module Day07.Test

open Expecto

open Tests

[<Tests>]
let integrationTests =
    {
        year = 2023
        day = 7
        part1 = part1 >> string
        part2 = part2 >> string
        readInput = readInput
    }
    |> Tests.build

[<EntryPoint>]
let main argv = runTestsInAssemblyWithCLIArgs [] argv
