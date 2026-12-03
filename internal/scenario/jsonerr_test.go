package scenario

import (
	"strings"
	"testing"
)

func TestJSONErrorsAreClean(t *testing.T) {
	cases := map[string]string{
		`{"name":"t","target":{"base_url":"http://x"},"scenarios":[{"name":"a","workload":{"model":"closed","vus":"ten","duration":"5s"},"steps":[]}]}`: "must be a number, found text",
		`{"nme":"x"}`: `field "nme" is not a known setting`,
		``:            "the file is empty",
	}
	for in, want := range cases {
		_, err := Load("t.JSON", strings.NewReader(in))
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: got %v, want %q", in, err, want)
		}
		if err != nil && (strings.Contains(err.Error(), "Go struct") || strings.Contains(err.Error(), "json: ")) {
			t.Errorf("%q: Go internals leaked: %v", in, err)
		}
	}
}
