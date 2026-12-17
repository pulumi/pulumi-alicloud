package branch

import (
	"fmt"
	"strings"
)

// Validate all identifiers before interpolating them into DDL.
func (a BranchArgs) createStatement(name string) (string, error) {
	source, err := quoteIdent(a.SourceDatabase)
	if err != nil {
		return "", err
	}
	branch, err := quoteIdent(name)
	if err != nil || len(name) > 64 {
		return "", fmt.Errorf("branchName must match [a-zA-Z0-9_]{1,64}")
	}
	data := "WITH DATA"
	if !boolOr(a.WithData, defaultWithData) {
		data = "WITHOUT DATA"
	}
	parts := []string{"CREATE BRANCH", branch, "FROM", source, data}
	seen := make(map[string]bool)
	for _, filter := range []struct {
		clause string
		tables []string
	}{{"INCLUDE TABLES", a.IncludeTables}, {"EXCLUDE TABLES", a.ExcludeTables}} {
		if len(filter.tables) == 0 {
			continue
		}
		var names []string
		for _, table := range filter.tables {
			ident, err := quoteIdent(table)
			if err != nil {
				return "", err
			}
			key := strings.ToLower(table)
			if seen[key] {
				return "", fmt.Errorf("duplicate table %q in table filters", table)
			}
			seen[key] = true
			names = append(names, ident)
		}
		parts = append(parts, filter.clause, "("+strings.Join(names, ", ")+")")
	}
	return strings.Join(parts, " "), nil
}
