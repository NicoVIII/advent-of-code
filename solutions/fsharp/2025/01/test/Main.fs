module Day01.Test

open Expecto
open Tests

[<Tests>]
let integrationTests =
    {
        year = 2025
        day = 1
        part1 = part1 >> string
        part2 = part2 >> string
        readInput = readInput
    }
    |> Tests.build

[<EntryPoint>]
let main argv = runTestsInAssemblyWithCLIArgs [] argv
