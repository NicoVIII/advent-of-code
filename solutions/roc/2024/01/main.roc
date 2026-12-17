app [main!] { pf: platform "https://github.com/roc-lang/basic-cli/releases/download/0.29.0/9WyaGWRAjfxQYBS6Q1BkXR3F1mauDvLUzQDaQmLVAWWC.tar.zst" }

import pf.File
import pf.Path
import pf.Stdout

NumType : U32

Data : (List(NumType), List(NumType))

parse : Str -> Data
parse = |input| {
	to_tuple : Str -> (NumType, NumType)
	to_tuple = |line| {
		parts = Str.split_on(line, "   ")
		match parts {
			[x, y] => {
				x_parsed = U32.from_str(x)
				y_parsed = U32.from_str(y)
				match (x_parsed, y_parsed) {
					(Ok(x_value), Ok(y_value)) => (x_value, y_value)
					_ => crash ("Failed to parse line")
				}
			}
			_ => crash ("Something went wrong parsing the input")
		}
	}

	Str.split_on(input, "\n")
		|> List.keep_if(|line| line != "")
		|> List.map(to_tuple)
	# Transform list of pairs to two lists
		|> List.fold(
			([], []),
			|(list1, list2), (el1, el2)|
				(
					List.append(list1, el1),
					List.append(list2, el2),
				),
		)
}

expect parse("1   2\n3   4\n5   6\n") == ([1, 3, 5], [2, 4, 6])

part1 : Data -> _
part1 = |(list1, list2)| {
	# Sort lists
	list1_sorted = List.sort(list1)
	list2_sorted = List.sort(list2)
	List.map2(list1_sorted, list2_sorted, U32.abs_diff)
		|> List.sum
}

part2 : Data -> _
part2 = |(list1, list2)| {
	List.map(
		list1,
		|x| {
			occurances = List.count_if(list2, |y| x == y) |> U64.to_u32_wrap
			x * occurances
		},
	)
		|> List.sum
}

main! = |args| {
	data =
		List.get(args, 1)?
			|> Path.from_os_str
			.read_utf8!()?
			|> parse
	Stdout.line!("Part1: ${part1(data).to_str()}")?
	Stdout.line!("Part2: ${part2(data).to_str()}")?
	Ok({})
}
