package version

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExactRequirementCheck(t *testing.T) {
	tests := []struct {
		requirement string
		version     string
		want        bool
	}{
		{"[1.55.1]", "1.55.1", true},
		{"[1.55.1]", "1.55.0", false},
		{"[1.2.15]", "1.2.15", true},
		{"[1.2.15]", "1.2.1", false},
		{"[1]", "1", true},
		{"[1]", "0", false},
		{"[12]", "12", true},
		{"[12]", "1", false},
		{"[1.0-rc1]", "1.0-rc1", true},
		{"[1.0-rc1]", "1.0-rc", false},
		{"[2.4.0,2.4.2],[2.4.4],[2.5.5]", "2.4.1", true},
		{"[2.4.0,2.4.2],[2.4.4],[2.5.5]", "2.4.4", true},
		{"[2.4.0,2.4.2],[2.4.4],[2.5.5]", "2.5.5", true},
		{"[2.4.0,2.4.2],[2.4.4],[2.5.5]", "2.5.0", false},
		{"[2.4.0,2.4.2],[2.4.4],[2.5.5]", "2.4.3", false},
		{"[1.0.0]", "1", true},
		{"[ 1.55.1 ]", "1.55.1", true},
		{"[ 1.55.1 ]", "1.55.0", false},
	}
	parsers := []struct {
		name  string
		parse func(string) (Comparer, error)
	}{
		{"NewRequirements", func(s string) (Comparer, error) { return NewRequirements(s) }},
		{"NewComparer", NewComparer},
	}

	for _, parser := range parsers {
		t.Run(parser.name, func(t *testing.T) {
			for _, tt := range tests {
				t.Run(fmt.Sprintf("%s %s", tt.version, tt.requirement), func(t *testing.T) {
					c, err := parser.parse(tt.requirement)
					require.NoError(t, err)
					v, err := NewVersion(tt.version)
					require.NoError(t, err)

					assert.Equal(t, tt.want, c.Check(v))
				})
			}
		})
	}
}
