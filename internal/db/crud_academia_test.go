package db

import "testing"

func TestNormalizarNivelAcademia(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "escolar vira a coluna escola", input: " escolar ", want: "escola"},
		{name: "superior permanece superior", input: "SUPERIOR", want: "superior"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := normalizarNivelAcademia(tt.input); got != tt.want {
				t.Fatalf("normalizarNivelAcademia(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}
