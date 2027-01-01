package phjson

import (
	"os"
	"os/exec"
	"sync"
	"testing"
)

const firstCallEnv = "PHJSON_FIRST_CALL_CHILD"

// The first calls of a process must be safe at the same moment. Other tests in this package
// have already used the config, so the check runs in a fresh copy of the test binary.
// The race itself is reported only with `go test -race`.
func TestFirstCallsAreConcurrentSafe(t *testing.T) {
	if os.Getenv(firstCallEnv) == "1" {
		const callers = 64
		start := make(chan struct{})
		var wg sync.WaitGroup
		for i := 0; i < callers; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				b, err := Marshal(map[string]string{"k": "<a&b>"})
				if err != nil {
					t.Errorf("Marshal: %v", err)
					return
				}
				if got, want := string(b), `{"k":"<a&b>"}`; got != want {
					t.Errorf("Marshal = %s, want %s", got, want)
				}
			}()
		}
		close(start)
		wg.Wait()
		return
	}

	cmd := exec.Command(os.Args[0], "-test.run=^TestFirstCallsAreConcurrentSafe$", "-test.count=1")
	cmd.Env = append(os.Environ(), firstCallEnv+"=1")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("first calls in a fresh process failed: %v\n%s", err, out)
	}
}

// The default output and the audit trail output must stay byte for byte the same.
func TestOutputUnchanged(t *testing.T) {
	t.Cleanup(func() { NewConfig(nil) })
	in := struct {
		A string  `json:"a"`
		N float64 `json:"n"`
		P *int    `json:"p"`
	}{A: "<x>&\"y\"", N: 1.5}
	const want = `{"a":"<x>&\"y\"","n":1.5,"p":null}`

	for name, setup := range map[string]func(){
		"default":     func() { NewConfig(nil) },
		"audit trail": ConfigureForAuditTrail,
	} {
		t.Run(name, func(t *testing.T) {
			setup()
			b, err := Marshal(in)
			if err != nil {
				t.Fatalf("Marshal: %v", err)
			}
			if string(b) != want {
				t.Fatalf("Marshal = %s, want %s", b, want)
			}
		})
	}
}
