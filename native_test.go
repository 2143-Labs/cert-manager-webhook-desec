package main

import (
	"testing"

	"github.com/cert-manager/cert-manager/pkg/acme/webhook/apis/acme/v1alpha1"
)

func TestNativeTxtSolver(t *testing.T) {
	s := &nativeTxtSolver{}
	if got := s.Name(); got != "native-txt" {
		t.Fatalf("Name() = %q, want %q", got, "native-txt")
	}
	ch := &v1alpha1.ChallengeRequest{ResolvedFQDN: "_acme-challenge.example.com."}
	if err := s.Present(ch); err != nil {
		t.Fatalf("Present() = %v, want nil", err)
	}
	if err := s.CleanUp(ch); err != nil {
		t.Fatalf("CleanUp() = %v, want nil", err)
	}
	if err := s.Initialize(nil, nil); err != nil {
		t.Fatalf("Initialize(nil, nil) = %v, want nil", err)
	}
}
