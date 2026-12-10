package support

import "strings"

var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// Contains turns user input into a LIKE pattern that matches it literally anywhere in a column.
func Contains(input string) string {
	return "%" + likeEscaper.Replace(input) + "%"
}
