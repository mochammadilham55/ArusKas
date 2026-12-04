package main

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
)

// SIDE EFFECT: membaca dan menulis file berhubungan dengan dunia luar,
// sehingga dipisahkan dari fungsi murni.

// Muat membaca transaksi. File yang belum ada dianggap data kosong.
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

// Simpan menulis seluruh transaksi ke file
func Simpan(path string, s []Transaksi) error {
	isi, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, isi, 0o644)
}
