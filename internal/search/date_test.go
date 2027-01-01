package search

import (
	"strings"
	"testing"
	"time"
)

func TestBuildDateFilter(t *testing.T) {
	today := time.Now().Format(dateLayout)

	tests := []struct {
		name                 string
		preset, since, until string
		want                 string
		wantErr              string
	}{
		{"sin fechas", "", "", "", "", ""},
		{"preset d", "d", "", "", "d", ""},
		{"preset today", "today", "", "", "d", ""},
		{"preset week", "WEEK", "", "", "w", ""},
		{"preset month", "month", "", "", "m", ""},
		{"preset y", "y", "", "", "y", ""},
		{"rango en -df", "2023-01-01..2023-12-31", "", "", "2023-01-01..2023-12-31", ""},
		{"rango invertido en -df", "2024-01-01..2023-01-01", "", "", "", "starts after"},
		{"rango con fecha mala", "2023-13-01..2023-12-31", "", "", "", "bad start"},
		{"preset invalido", "3w", "", "", "", "use d, w, m, y"},
		{"since y until", "", "2023-01-01", "2023-12-31", "2023-01-01..2023-12-31", ""},
		{"since solo llega hasta hoy", "", "2023-01-01", "", "2023-01-01.." + today, ""},
		{"until solo empieza en el piso", "", "", "2023-12-31", dateFloor + "..2023-12-31", ""},
		{"since despues de until", "", "2024-01-01", "2023-01-01", "", "after -until"},
		{"since mal formado", "", "01/01/2023", "", "", "-since"},
		{"until mal formado", "", "", "ayer", "", "-until"},
		{"df mezclado con since", "y", "2023-01-01", "", "", "cannot be combined"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := BuildDateFilter(tt.preset, tt.since, tt.until)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("err = %v, want it to contain %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
