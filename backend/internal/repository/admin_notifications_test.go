package repository

import "testing"

func TestValidNotificationID(t *testing.T) {
	tests := []struct {
		id   string
		want bool
	}{
		{"123e4567-e89b-12d3-a456-426614174000", true},
		{"123E4567-E89B-12D3-A456-426614174000", true},
		{"", false},
		{"123e4567e89b12d3a456426614174000", false},
		{"123e4567-e89b-12d3-a456-42661417400z", false},
		{"123e4567/e89b-12d3-a456-426614174000", false},
	}
	for _, test := range tests {
		if got := ValidNotificationID(test.id); got != test.want {
			t.Errorf("ValidNotificationID(%q) = %t, want %t", test.id, got, test.want)
		}
	}
}
