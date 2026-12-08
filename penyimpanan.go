package main

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
)

func Muat(path string) ([]Transaksi, error) {
	isi, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	var s []Transaksi
	err = json.Unmarshal(isi, &s)
	return s, err
}

func Simpan(path string, s []Transaksi) error {
	isi, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, isi, 0o644)
}
