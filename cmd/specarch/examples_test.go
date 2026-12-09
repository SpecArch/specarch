package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

// TestWaterfallExampleHoldsItsScopeLock checks examples/fines-contract, the
// worked example of the waterfall mode: its sign-off holds a digest, and
// the scope lock gives no warning there. A warning does not change the
// exit status of validate, so nothing else fails when a locked file of the
// example changes and its sign-off is not written again with specarch log
// signoff.
func TestWaterfallExampleHoldsItsScopeLock(t *testing.T) {
	const example = "../../examples/fines-contract"
	record, err := os.ReadFile(example + "/records/gate-signoffs/GS-1.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(record, []byte("digest: sha256:")) {
		t.Fatalf("GS-1 of %s holds no digest, so this test checks nothing; write the sign-off with specarch log signoff", example)
	}
	var stdout, stderr bytes.Buffer
	if status := run([]string{"validate", example}, &stdout, &stderr); status != 0 {
		t.Fatalf("validate %s exits %d\n%s%s", example, status, stdout.String(), stderr.String())
	}
	for _, line := range strings.Split(stdout.String(), "\n") {
		if strings.Contains(line, ": scope_lock: ") {
			t.Errorf("the worked example warns scope_lock; remove records/gate-signoffs/GS-1.yaml and write it again with specarch log signoff (the same gate, role and date):\n%s", line)
		}
	}
}
