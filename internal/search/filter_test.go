package search

import (
	"reflect"
	"testing"
)

func TestParseDomainList(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want []string
	}{
		{"vacio", "", []string{}},
		{"coma", "go.dev,pkg.go.dev", []string{"go.dev", "pkg.go.dev"}},
		{"espacios", "go.dev  pkg.go.dev", []string{"go.dev", "pkg.go.dev"}},
		{"url pegada", "https://www.Example.com/path?q=1", []string{"example.com"}},
		{"www y mayusculas", "WWW.GitHub.com", []string{"github.com"}},
		{"duplicados", "go.dev,GO.dev,www.go.dev", []string{"go.dev"}},
		{"ruta sin esquema", "example.com/foo", []string{"example.com"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := parseDomainList(tt.raw); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFilterMatch(t *testing.T) {
	r := SearchResult{Title: "Intro Tutorial", URL: "https://blog.go.dev/post", Description: "About MyPy and typing"}

	tests := []struct {
		name                         string
		only, exclude, include, excl string
		url                          string
		want                         bool
	}{
		{"sin filtros", "", "", "", "", "", true},
		{"dominio exacto", "blog.go.dev", "", "", "", "", true},
		{"subdominio casa con dominio base", "go.dev", "", "", "", "", true},
		{"pkg.go.dev es subdominio de go.dev", "go.dev", "", "", "", "https://pkg.go.dev/std", true},
		{"go.dev no casa con pkg.go.dev", "pkg.go.dev", "", "", "", "https://go.dev/", false},
		{"dominio parecido no casa", "go.dev", "", "", "", "https://nogo.dev/", false},
		{"exclude dominio", "", "go.dev", "", "", "", false},
		{"exclude otro dominio", "", "github.com", "", "", "", true},
		{"include regex en titulo", "", "", "tutorial", "", "", true},
		{"include regex en descripcion insensible", "", "", "mypy", "", "", true},
		{"include regex sin coincidencia", "", "", "rust", "", "", false},
		{"exclude regex", "", "", "", "tutorial|youtube", "", false},
		{"la URL no se busca con regex", "", "", "post", "", "", false},
		{"combinado", "go.dev", "", "typing", "youtube", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, err := BuildFilter(tt.only, tt.exclude, tt.include, tt.excl)
			if err != nil {
				t.Fatal(err)
			}
			res := r
			if tt.url != "" {
				res.URL = tt.url
			}
			if got := f.Match(res); got != tt.want {
				t.Errorf("Match = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestBuildFilter(t *testing.T) {
	t.Run("sin banderas devuelve nil", func(t *testing.T) {
		f, err := BuildFilter("", "", "", "")
		if err != nil || f != nil {
			t.Errorf("got %v, %v; want nil, nil", f, err)
		}
		if f.Active() {
			t.Error("un filtro nil no debe estar activo")
		}
		if !f.Match(SearchResult{}) {
			t.Error("un filtro nil deja pasar todo")
		}
	})
	t.Run("regex invalida -g", func(t *testing.T) {
		if _, err := BuildFilter("", "", "(", ""); err == nil {
			t.Error("esperaba error")
		}
	})
	t.Run("regex invalida -G", func(t *testing.T) {
		if _, err := BuildFilter("", "", "", "["); err == nil {
			t.Error("esperaba error")
		}
	})
}
