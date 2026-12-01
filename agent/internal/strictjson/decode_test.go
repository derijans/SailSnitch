// SPDX-License-Identifier: GPL-3.0-or-later

package strictjson

import (
	"strings"
	"testing"
)

const testLimit = 64

type sample struct {
	Name  string   `json:"name"`
	Items []string `json:"items"`
}

func TestDecodeReadsKnownFields(t *testing.T) {
	var got sample
	if err := Decode([]byte(`{"name":"curl","items":["a","b"]}`), testLimit, &got); err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if got.Name != "curl" || len(got.Items) != 2 {
		t.Errorf("decoded %+v", got)
	}
}

func TestDecodeRefusesLooseInput(t *testing.T) {
	cases := map[string]string{
		"unknown key":       `{"name":"curl","extra":1}`,
		"repeated key":      `{"name":"curl","name":"wget"}`,
		"data after object": `{"name":"curl"} {}`,
		"array":             `["name"]`,
		"wrong type":        `{"name":7}`,
		"too long":          `{"name":"` + strings.Repeat("x", testLimit) + `"}`,
		"empty":             ``,
	}
	for name, raw := range cases {
		t.Run(name, func(t *testing.T) {
			var got sample
			if err := Decode([]byte(raw), testLimit, &got); err == nil {
				t.Errorf("Decode(%s) accepted %+v", raw, got)
			}
		})
	}
}
