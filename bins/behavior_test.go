package bins

import (
	"testing"
)

func TestCloneShape(t *testing.T) {
	got := CloneLayout([][]string{{"a"}, {"b"}})
	if len(got) != 2 {
		t.Fatal(got)
	}
}
