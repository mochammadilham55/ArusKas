package main

import (
	"slices"
	"testing"
)

// Fungsi murni mudah diuji: beri input, bandingkan hasilnya.

var contoh = []Transaksi{
	{ID: 1, Nama: "Gaji", Jumlah: 5000},
	{ID: 2, Nama: "Makan siang", Jumlah: -1500},
	{ID: 3, Nama: "Bonus", Jumlah: 700},
	{ID: 4, Nama: "MAKAN malam", Jumlah: -200},
}

func TestSaldo(t *testing.T) {
	if got := Saldo(contoh); got != 4000 {
		t.Errorf("Saldo = %d, seharusnya 4000", got)
	}
	if got := Saldo(nil); got != 0 {
		t.Errorf("Saldo kosong = %d, seharusnya 0", got)
	}
}

func TestSaring(t *testing.T) {
	kasus := []struct {
		jenis, cari string
		want        []int // ID yang diharapkan
	}{
		{"", "", []int{1, 2, 3, 4}},
		{"masuk", "", []int{1, 3}},
		{"keluar", "", []int{2, 4}},
		{"", "makan", []int{2, 4}},
		{"keluar", "malam", []int{4}},
		{"masuk", "makan", nil},
	}

	for _, k := range kasus {
		got := Map(Saring(contoh, k.jenis, k.cari), func(t Transaksi) int { return t.ID })
		if !slices.Equal(got, k.want) {
			t.Errorf("Saring(%q, %q) = %v, seharusnya %v", k.jenis, k.cari, got, k.want)
		}
	}
}

func TestDataLamaTidakBerubah(t *testing.T) {
	asli := slices.Clone(contoh)

	if got := Tambah(asli, Transaksi{Nama: "Baru", Jumlah: 1}); len(got) != 5 || got[4].ID != 5 {
		t.Errorf("Tambah = %v", got)
	}
	if got := Hapus(asli, 2); len(got) != 3 || got[1].ID != 3 {
		t.Errorf("Hapus = %v", got)
	}
	if !slices.Equal(asli, contoh) {
		t.Errorf("data asli berubah: %v", asli)
	}
}

func TestBuatTransaksi(t *testing.T) {
	got, err := BuatTransaksi("  Gaji  ", " 5000 ")
	if want := (Transaksi{Nama: "Gaji", Jumlah: 5000}); err != nil || got != want {
		t.Errorf("hasil = %v, %v", got, err)
	}

	salah := [][2]string{
		{"", "5000"}, {"A", ""}, {"A", "abc"}, {"A", "1.5"},
		{"A", "0"}, {"A", "1000000000001"}, {"A", "-1000000000001"},
	}
	for _, s := range salah {
		if _, err := BuatTransaksi(s[0], s[1]); err == nil {
			t.Errorf("BuatTransaksi(%q, %q) seharusnya ditolak", s[0], s[1])
		}
	}
}

func TestRupiah(t *testing.T) {
	kasus := map[int]string{
		0: "Rp 0", 999: "Rp 999", 1000: "Rp 1.000",
		5000000: "Rp 5.000.000", -1500: "-Rp 1.500",
	}
	for n, want := range kasus {
		if got := Rupiah(n); got != want {
			t.Errorf("Rupiah(%d) = %q, seharusnya %q", n, got, want)
		}
	}
}
