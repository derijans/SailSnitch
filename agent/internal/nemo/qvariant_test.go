// SPDX-License-Identifier: GPL-3.0-or-later

package nemo

import (
	"bytes"
	"encoding/base64"
	"strings"
	"testing"
)

func TestStringVariantMatchesQDataStreamLayout(t *testing.T) {
	want := []byte{
		0, 0, 0, 10,
		0,
		0, 0, 0, 4,
		0, 'o', 0, 'k',
	}

	if got := stringVariant("ok"); !bytes.Equal(got, want) {
		t.Fatalf("stringVariant(ok) = % x, want % x", got, want)
	}
}

func TestStringVariantEncodesNonASCIIAsUTF16(t *testing.T) {
	got := stringVariant("ä")

	if !bytes.Equal(got[5:], []byte{0, 0, 0, 2, 0x00, 0xe4}) {
		t.Fatalf("stringVariant(ä) payload = % x, want UTF-16BE 00 e4", got[5:])
	}
}

func TestRemoteActionNamesTargetAndEncodesArguments(t *testing.T) {
	target := ActionTarget{Service: "org.sailsnitch.Agent", Path: "/org/sailsnitch/Agent", Interface: "org.sailsnitch.Agent"}

	fields := strings.Fields(remoteAction(target, "Answer", "token", "allow"))

	if len(fields) != 6 || fields[3] != "Answer" {
		t.Fatalf("remoteAction fields = %v, want service, path, interface, method and two arguments", fields)
	}
	decoded, err := base64.StdEncoding.DecodeString(fields[5])
	if err != nil || !bytes.Equal(decoded, stringVariant("allow")) {
		t.Fatalf("last argument decodes to % x, %v; want the allow variant", decoded, err)
	}
}
