app [main!] { pf: platform "https://github.com/roc-lang/basic-cli/releases/download/0.28.1/7brgwR8YUqfeGrkdfF1V4GPPN7DnP7ftqub9KcrTEZtr.tar.zst" }

import pf.File
import pf.Path
import pf.Stdout

Data : Str

parse1 : Data -> _
parse1 = |data| {
    Str.split_on(data, "mul(")
    |> List.drop_first(1) # First part is never part of a valid pattern
    |> List.keep_oks(
        |line| {
            param_str_result =
                Str.split_on(line, ")")
                |> List.get(0)
            match param_str_result {
                Ok(param_str) => {
                    params =
                        param_str
                        |> Str.split_on(",")
                        |> List.map(U32.from_str)
                    match params {
                        [Ok(param1), Ok(param2)] => Ok((param1, param2))
                        _ => Err({})
                    }}

                Err(_) => Err({})
            }
        }
    )
}

expect parse1("mul(1,2)mul(3,4)") == [(1, 2), (3, 4)]
expect parse1("mul( 1,2 )mul(3,4)mul(#5,6+)") == [(3, 4)]

part1 : Data -> _
part1 = |data| {
    parse1(data)
    |> List.map(|(param1, param2)| param1 * param2)
    |> List.sum
}

main! = |args| {
	input =
		List.get(args, 1)?
			|> Path.from_os_str
			.read_utf8!()?
    Stdout.line!("Part1: ${part1(input).to_str()}")?
    # Stdout.line!("Part2: ${part2(input).to_str()}")?
    Ok({})
}
