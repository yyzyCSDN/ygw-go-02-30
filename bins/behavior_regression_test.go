package bins

import (
	"testing"
)

func TestRegressionBehavior(t *testing.T) {
	original := [][]string{{"a", "b"}}
	copy := CloneLayout(original)
	copy[0][0] = "changed"
	if original[0][0] != "a" {
		t.Fatal("clone shares nested row")
	}
}
