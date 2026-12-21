package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

func Load(path string) (*List, error) {

	data, err := os.ReadFile(path)

	if errors.Is(err, os.ErrNotExist) {
		return &List{}, nil
	}

	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}

	var l List
	if err := json.Unmarshal(data, &l); err != nil {
		return nil, fmt.Errorf("parsing %s: %w", path, err)
	}
	return &l, nil

}

func Save(path string, l *List) error {

	data, err := json.MarshalIndent(l, "", "  ")

	if err != nil {
		return fmt.Errorf("encoding tasks: %w", err)
	}

	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("writing %s: %w", path, err)
	}

	return nil

}
