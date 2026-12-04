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
	const tgl = "2026-12-04"

	// pemasukan: kategori diabaikan
	got, err := BuatTransaksi("  Gaji  ", " 5000 ", tgl, "Makanan")
	if want := (Transaksi{Nama: "Gaji", Jumlah: 5000, Tanggal: tgl}); err != nil || got != want {
		t.Errorf("hasil = %v, %v", got, err)
	}
	// pengeluaran tanpa kategori menjadi "Lainnya"
	if got, err := BuatTransaksi("A", "-1", tgl, ""); err != nil || got.Kategori != "Lainnya" {
		t.Errorf("hasil = %v, %v", got, err)
	}

	salah := [][4]string{
		{"", "5000", tgl}, {"A", "", tgl}, {"A", "abc", tgl}, {"A", "1.5", tgl},
		{"A", "0", tgl}, {"A", "1000000000001", tgl}, {"A", "-1000000000001", tgl},
		{"A", "5", ""}, {"A", "5", "2026-02-30"}, {"A", "-5", tgl, "Ngasal"},
	}
	for _, s := range salah {
		if _, err := BuatTransaksi(s[0], s[1], s[2], s[3]); err == nil {
			t.Errorf("BuatTransaksi(%q) seharusnya ditolak", s)
		}
	}
}

func TestGanti(t *testing.T) {
	asli := slices.Clone(contoh)
	got := Ganti(asli, Transaksi{ID: 2, Nama: "Sarapan", Jumlah: -1000})
	if len(got) != 4 || got[1].Nama != "Sarapan" || got[0] != contoh[0] {
		t.Errorf("Ganti = %v", got)
	}
	if !slices.Equal(asli, contoh) {
		t.Errorf("data asli berubah: %v", asli)
	}
}

func TestGrafik(t *testing.T) {
	s := []Transaksi{
		{ID: 1, Jumlah: 1000, Tanggal: "2026-11-01"},
		{ID: 2, Jumlah: -300, Tanggal: "2026-12-01", Kategori: "Makanan"},
		{ID: 3, Jumlah: -100, Tanggal: "2026-12-02", Kategori: "Hiburan"},
		{ID: 4, Jumlah: -100}, // data lama: tanpa tanggal dan kategori
	}

	k := PerKategori(s)
	if len(k) != 3 || k[0] != (Batang{"Makanan", "Rp 300 (60%)", 100, "keluar"}) || k[1].Label != "Hiburan" || k[2].Label != "Lainnya" {
		t.Errorf("PerKategori = %v", k)
	}

	b := PerBulan(s)
	if len(b) != 2 || b[0].Nama != "November 2026" || b[0].Masuk.Persen != 100 || b[1].Keluar.Nilai != "Rp 400" || b[1].Keluar.Persen != 40 {
		t.Errorf("PerBulan = %v", b)
	}

	if len(PerKategori(nil)) != 0 || len(PerBulan(nil)) != 0 {
		t.Error("grafik data kosong seharusnya kosong")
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
