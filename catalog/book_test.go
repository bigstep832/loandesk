package catalog

import (
	"reflect"
	"strings"
	"testing"
)

func TestLoadCSV(t *testing.T) {
	const header = "id,title,loan_days\n"
	got, err := LoadCSV(strings.NewReader(header + "0,Zero ID,0\n7,Already lent,30\n"))
	want := []Book{{ID: 0, Title: "Zero ID"}, {ID: 7, Title: "Already lent", LoanDays: 30}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("LoadCSV = %v, %v; want %v", got, err, want)
	}

	for _, tt := range []struct {
		name, input, message string
	}{
		{"missing header", "", "line 1:"},
		{"wrong header", "id,name,loan_days\n", "line 1:"},
		{"header after blank line", "\n" + header, "line 1:"},
		{"noninteger ID", header + "1.5,Book,0\n", "line 2:"},
		{"negative ID", header + "-1,Book,0\n", "line 2:"},
		{"empty title", header + "7,,0\n", "line 2:"},
		{"negative days", header + "7,Book,-1\n", "line 2:"},
		{"nonnumeric days", header + "7,Book,days\n", "line 2:"},
		{"wrong field count", header + "7,Book\n", "line 2:"},
		{"duplicate ID", header + "7,Book,0\n0,Other,0\n7,Again,0\n", "line 4: duplicate id 7 (first seen on line 2)"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, err := LoadCSV(strings.NewReader(tt.input))
			if err == nil || !strings.HasPrefix(err.Error(), tt.message) {
				t.Fatalf("error = %v; want prefix %q", err, tt.message)
			}
		})
	}
}
