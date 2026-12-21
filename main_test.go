package main

import "testing"

func TestSelectSolvers(t *testing.T) {
	for _, tc := range []struct{ name, want string }{
		{"", "desec"},
		{"desec", "desec"},
		{"native-txt", "native-txt"},
	} {
		got, err := selectSolvers(tc.name)
		if err != nil {
			t.Fatalf("selectSolvers(%q) error: %v", tc.name, err)
		}
		if len(got) != 1 {
			t.Fatalf("selectSolvers(%q) returned %d solvers, want 1", tc.name, len(got))
		}
		if n := got[0].Name(); n != tc.want {
			t.Fatalf("selectSolvers(%q) = %q, want %q", tc.name, n, tc.want)
		}
	}
	for _, name := range []string{"desec,native-txt", "native", "DESEC"} {
		if _, err := selectSolvers(name); err == nil {
			t.Fatalf("selectSolvers(%q) = nil error, want error", name)
		}
	}
}
