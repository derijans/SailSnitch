// SPDX-License-Identifier: GPL-3.0-or-later

package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const jsonIndent = "    "

// SaveFields sets top-level keys of the configuration file and keeps every
// other key as it is. The file is replaced atomically and keeps its mode.
// It returns the new file content.
func SaveFields(configFile string, fields map[string]any) ([]byte, error) {
	info, err := os.Stat(configFile)
	if err != nil {
		return nil, err
	}
	merged, err := mergeFields(configFile, fields)
	if err != nil {
		return nil, err
	}
	if err := replaceFile(configFile, merged, info.Mode().Perm()); err != nil {
		return nil, err
	}
	return merged, nil
}

func mergeFields(configFile string, fields map[string]any) ([]byte, error) {
	raw, err := os.ReadFile(configFile)
	if err != nil {
		return nil, err
	}
	var document map[string]json.RawMessage
	if err := json.Unmarshal(raw, &document); err != nil {
		return nil, fmt.Errorf("configuration %s is not a JSON object: %w", configFile, err)
	}
	for key, value := range fields {
		encoded, err := json.Marshal(value)
		if err != nil {
			return nil, err
		}
		document[key] = encoded
	}
	merged, err := json.MarshalIndent(document, "", jsonIndent)
	if err != nil {
		return nil, err
	}
	if _, err := Parse(merged); err != nil {
		return nil, fmt.Errorf("changed configuration is not valid: %w", err)
	}
	return merged, nil
}

func replaceFile(path string, content []byte, mode os.FileMode) (err error) {
	temporary, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".*")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			os.Remove(temporary.Name())
		}
	}()
	if err := writeAndSync(temporary, content, mode); err != nil {
		return err
	}
	return os.Rename(temporary.Name(), path)
}

func writeAndSync(file *os.File, content []byte, mode os.FileMode) error {
	writeErr := writeContent(file, content, mode)
	return errors.Join(writeErr, file.Close())
}

func writeContent(file *os.File, content []byte, mode os.FileMode) error {
	if err := file.Chmod(mode); err != nil {
		return err
	}
	if _, err := file.Write(content); err != nil {
		return err
	}
	return file.Sync()
}
