// SPDX-License-Identifier: GPL-3.0-or-later

package rule

import (
	"errors"
	"testing"
)

func TestValidateNameAcceptsPlainNames(t *testing.T) {
	for _, name := range []string{"000-allow-localhost", "allow-always-app.sailfish-browser-jolla.com", "A_1"} {
		if err := ValidateName(name); err != nil {
			t.Errorf("ValidateName(%q) = %v, want nil", name, err)
		}
	}
}

func TestValidateNameRejectsPathsOutsideTheRulesDirectory(t *testing.T) {
	for _, name := range []string{"", "../../../etc/cron.d/evil", "a/b", ".hidden", "..", "rule\x00x", "with space"} {
		if err := ValidateName(name); !errors.Is(err, errInvalidRuleName) {
			t.Errorf("ValidateName(%q) = %v, want errInvalidRuleName", name, err)
		}
	}
}

func TestLoaderRefusesToSaveOrDeleteOutsideTheRulesDirectory(t *testing.T) {
	loader, err := NewLoader(false)
	if err != nil {
		t.Fatal(err)
	}
	loader.Path = t.TempDir()
	operator, _ := NewOperator(Simple, false, OpTrue, "", nil)
	escaping := Create("../escape", "", true, false, false, Allow, Always, operator)

	if err := loader.Add(escaping, true); !errors.Is(err, errInvalidRuleName) {
		t.Errorf("Add() error = %v, want errInvalidRuleName", err)
	}
	if err := loader.Replace(escaping, true); !errors.Is(err, errInvalidRuleName) {
		t.Errorf("Replace() error = %v, want errInvalidRuleName", err)
	}
	if err := loader.Delete("../escape"); !errors.Is(err, errInvalidRuleName) {
		t.Errorf("Delete() error = %v, want errInvalidRuleName", err)
	}
}
