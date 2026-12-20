package main

import (
	"bytes"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestReplayInsert(t *testing.T) {
	cases := []struct{ name, input, expected string }{
		{"a restored ID", `{"commits":[false,true],"restore":true}`, `{"attempts":2,"id":"row-2","status":"committed"}`},
		{"a stale ID", `{"commits":[false,true],"restore":false}`, `{"attempts":1,"id":"row-1","status":"rejected"}`},
		{"all attempts rolling back", `{"commits":[false],"restore":true}`, `{"attempts":1,"id":"","status":"exhausted"}`},
		{"an empty trace", `{"commits":[],"restore":true}`, ""},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			var out bytes.Buffer
			err := run(strings.NewReader(test.input), &out)
			if test.expected == "" {
				if err == nil || out.Len() != 0 {
					t.Fatalf("expected rejection, got %q and %v", out.String(), err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			var got, want any
			if err := json.Unmarshal(out.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal([]byte(test.expected), &want); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("got %s, want %s", out.String(), test.expected)
			}
		})
	}
}

func TestInputBoundary(t *testing.T) {
	for _, bad := range []string{"{", "null", "[]", `{"unexpected":true}`, "{} {}"} {
		if err := run(strings.NewReader(bad), &bytes.Buffer{}); err == nil {
			t.Errorf("accepted %s", bad)
		}
	}
}
