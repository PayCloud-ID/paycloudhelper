package phtrace

import (
	"testing"
)

func TestPropagator_nonNil(t *testing.T) {
	if Propagator() == nil {
		t.Fatal("Propagator() returned nil")
	}
}

func TestResource_beforeInitNil(t *testing.T) {
	if Resource() != nil {
		t.Fatal("Resource() should be nil before Init")
	}
}
