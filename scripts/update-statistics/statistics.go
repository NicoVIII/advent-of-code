package main

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

type year int

type day int

// Where a tracked file sits: <root folder>/<language>/.../<year>/.../<day>.
type location struct {
	language string
	year     year
	day      *day
	isTest   bool
}

type codeFile struct {
	location
	lines int
}

type section struct {
	title string
	files []codeFile
}

type row struct {
	name   string
	values map[year]int
}

var (
	yearPattern = regexp.MustCompile(`(?i)^(?:year)?(20\d\d)$`)
	dayPattern  = regexp.MustCompile(`(?i)^(?:day)?(0?[1-9]|1\d|2[0-5])$`)
	testFolders = []string{"test", "tests"}
	notCode     = []string{
		"", ".csproj", ".fsproj", ".json", ".lock", ".md", ".png", ".sln", ".slnx",
		".svg", ".toml", ".txt", ".xml", ".yaml", ".yml",
	}
	languageNames = map[string]string{"fsharp": "F#", "csharp": "C#"}
)

// suffix is the extension of a file name, where a name that only starts with a dot, like
// ".gitignore", has none.
func suffix(name string) string {
	index := strings.LastIndex(name, ".")
	if index <= 0 {
		return ""
	}
	return name[index:]
}

// firstNumber returns the position and number of the first name the pattern matches.
func firstNumber(pattern *regexp.Regexp, names []string) (int, int, bool) {
	for index, name := range names {
		if match := pattern.FindStringSubmatch(name); match != nil {
			number, err := strconv.Atoi(match[1])
			if err != nil {
				panic(err)
			}
			return index, number, true
		}
	}
	return 0, 0, false
}

// locate places a path from the repository root, and reports false for files that aren't code or
// belong to no year.
func locate(path string) (location, bool) {
	parts := strings.Split(path, "/")
	file := parts[len(parts)-1]
	extension := suffix(file)
	if len(parts) < 3 || slices.Contains(notCode, strings.ToLower(extension)) {
		return location{}, false
	}
	names := append(slices.Clone(parts[2:len(parts)-1]), strings.TrimSuffix(file, extension))
	yearIndex, yearNumber, found := firstNumber(yearPattern, names)
	if !found {
		return location{}, false
	}
	result := location{
		language: parts[1],
		year:     year(yearNumber),
		isTest:   slices.ContainsFunc(names, func(name string) bool { return slices.Contains(testFolders, name) }),
	}
	if _, dayNumber, found := firstNumber(dayPattern, names[yearIndex+1:]); found {
		solved := day(dayNumber)
		result.day = &solved
	}
	return result, true
}

func languageName(folder string) string {
	if name, found := languageNames[folder]; found {
		return name
	}
	if folder == "" {
		return folder
	}
	return strings.ToUpper(folder[:1]) + strings.ToLower(folder[1:])
}

// languagesWithoutDays lists the languages with files in them but no day the layout makes out.
func languagesWithoutDays(paths []string, files []codeFile) []string {
	withDays := map[string]bool{}
	for _, file := range files {
		if file.day != nil {
			withDays[file.language] = true
		}
	}
	var languages []string
	for _, path := range paths {
		parts := strings.Split(path, "/")
		if len(parts) > 2 && !withDays[parts[1]] && !slices.Contains(languages, parts[1]) {
			languages = append(languages, parts[1])
		}
	}
	slices.Sort(languages)
	return languages
}

func table(rows []row, years []year) string {
	headers := make([]string, len(years))
	for index, year := range years {
		headers[index] = strconv.Itoa(int(year))
	}
	lines := []string{
		"| | " + strings.Join(headers, " | ") + " |",
		"|---|" + strings.Repeat("---:|", len(years)),
	}
	for _, row := range rows {
		cells := make([]string, len(years))
		for index, year := range years {
			if value, found := row.values[year]; found {
				cells[index] = strconv.Itoa(value)
			}
		}
		lines = append(lines, "| "+row.name+" | "+strings.Join(cells, " | ")+" |")
	}
	return strings.Join(lines, "\n")
}

func sortedRows(values map[string]map[year]int) []row {
	rows := make([]row, 0, len(values))
	for _, name := range slices.Sorted(maps.Keys(values)) {
		rows = append(rows, row{name, values[name]})
	}
	return rows
}

func countDays(days map[year]map[day]bool) map[year]int {
	counts := map[year]int{}
	for year, found := range days {
		counts[year] = len(found)
	}
	return counts
}

func daysTable(files []codeFile, years []year) string {
	byLanguage := map[string]map[year]map[day]bool{}
	anyLanguage := map[year]map[day]bool{}
	add := func(days map[year]map[day]bool, file codeFile) {
		if days[file.year] == nil {
			days[file.year] = map[day]bool{}
		}
		days[file.year][*file.day] = true
	}
	for _, file := range files {
		if file.day == nil || file.isTest {
			continue
		}
		name := languageName(file.language)
		if byLanguage[name] == nil {
			byLanguage[name] = map[year]map[day]bool{}
		}
		add(byLanguage[name], file)
		add(anyLanguage, file)
	}
	counts := map[string]map[year]int{}
	for name, days := range byLanguage {
		counts[name] = countDays(days)
	}
	rows := append(sortedRows(counts), row{"**Any language**", countDays(anyLanguage)})
	return table(rows, years)
}

func linesByLanguage(files []codeFile) []row {
	lines := map[string]map[year]int{}
	for _, file := range files {
		name := languageName(file.language)
		if lines[name] == nil {
			lines[name] = map[year]int{}
		}
		lines[name][file.year] += file.lines
	}
	return sortedRows(lines)
}

func treemap(lines []row) string {
	output := []string{"```mermaid", "treemap-beta"}
	for _, row := range lines {
		output = append(output, `"`+row.name+`"`)
		for _, year := range slices.Sorted(maps.Keys(row.values)) {
			if count := row.values[year]; count != 0 {
				output = append(output, fmt.Sprintf(`    "%d": %d`, year, count))
			}
		}
	}
	return strings.Join(append(output, "```"), "\n")
}

func renderSection(section section) string {
	if len(section.files) == 0 {
		return "## " + section.title + "\n\nNothing here yet."
	}
	var years []year
	for _, file := range section.files {
		if !slices.Contains(years, file.year) {
			years = append(years, file.year)
		}
	}
	slices.Sort(years)
	lines := linesByLanguage(section.files)
	return fmt.Sprintf(`## %s

### Days with a solution

%s

### Lines of code

%s

<details>
<summary>As a table</summary>

%s

</details>`, section.title, daysTable(section.files, years), treemap(lines), table(lines, years))
}

const intro = `<!-- Generated by scripts/update-statistics, changes here get overwritten. -->

# Statistics

A day counts as soon as there is code for it, even if only one part is solved. Lines of code cover everything in the year folders, including tests and comments, but no empty lines. Each treemap has its own scale.`

func page(sections []section) string {
	parts := []string{intro}
	for _, section := range sections {
		parts = append(parts, renderSection(section))
	}
	return strings.Join(parts, "\n\n") + "\n"
}
