package main

import (
	"errors"
	"slices"
	"strconv"
	"strings"
)

// Semua fungsi di file ini adalah FUNGSI MURNI: hasilnya hanya bergantung
// pada input, dan tidak mengubah apa pun di luar fungsi.

// MaksJumlah: batas nilai satu transaksi (Rp 1 triliun)
const MaksJumlah = 1_000_000_000_000

type Transaksi struct {
	ID     int
	Nama   string
	Jumlah int // negatif = pengeluaran
}

// ---------- Validasi (ERROR HANDLING: error dikembalikan sebagai nilai) ----------

// BuatTransaksi memeriksa input form
func BuatTransaksi(nama, jumlah string) (Transaksi, error) {
	nama = strings.TrimSpace(nama)
	if nama == "" {
		return Transaksi{}, errors.New("nama wajib diisi")
	}

	n, err := strconv.Atoi(strings.TrimSpace(jumlah))
	if err != nil {
		return Transaksi{}, errors.New("jumlah harus berupa bilangan bulat")
	}
	if n == 0 {
		return Transaksi{}, errors.New("jumlah tidak boleh nol")
	}
	if n < -MaksJumlah || n > MaksJumlah {
		return Transaksi{}, errors.New("jumlah melebihi batas Rp 1 triliun")
	}

	return Transaksi{Nama: nama, Jumlah: n}, nil
}

// ---------- Syarat untuk Filter ----------

func Pemasukan(t Transaksi) bool {
	return t.Jumlah > 0
}

func Pengeluaran(t Transaksi) bool {
	return t.Jumlah < 0
}

// NamaMengandung adalah CLOSURE: fungsi yang dikembalikan "mengingat" kata
func NamaMengandung(kata string) func(Transaksi) bool {
	kata = strings.ToLower(kata)
	return func(t Transaksi) bool {
		return strings.Contains(strings.ToLower(t.Nama), kata)
	}
}

// Saring menggabungkan syarat sesuai pilihan pengguna
func Saring(s []Transaksi, jenis, kata string) []Transaksi {
	// FIRST-CLASS FUNCTION: fungsi disimpan di dalam slice
	var syarat []func(Transaksi) bool

	switch jenis {
	case "masuk":
		syarat = append(syarat, Pemasukan)
	case "keluar":
		syarat = append(syarat, Pengeluaran)
	}
	if kata != "" {
		syarat = append(syarat, NamaMengandung(kata))
	}

	return Filter(s, Semua(syarat...))
}

// ---------- Perubahan data (IMMUTABILITY: data lama tidak diubah) ----------

// Tambah menghasilkan daftar baru berisi transaksi tambahan dengan ID baru
func Tambah(s []Transaksi, t Transaksi) []Transaksi {
	idTerbesar := Reduce(s, 0, func(m int, x Transaksi) int {
		return max(m, x.ID)
	})
	t.ID = idTerbesar + 1
	return append(slices.Clone(s), t)
}

// Hapus menghasilkan daftar baru tanpa transaksi dengan ID tersebut
func Hapus(s []Transaksi, id int) []Transaksi {
	return Filter(s, func(t Transaksi) bool { // fungsi anonim
		return t.ID != id
	})
}

// ---------- Perhitungan ----------

// Saldo menjumlahkan seluruh transaksi dengan Reduce
func Saldo(s []Transaksi) int {
	return Reduce(s, 0, func(total int, t Transaksi) int {
		return total + t.Jumlah
	})
}

// ---------- Tampilan ----------

// Rupiah: contoh 5000000 menjadi "Rp 5.000.000"
func Rupiah(n int) string {
	angka := strconv.Itoa(n)
	tanda := ""
	if n < 0 {
		tanda, angka = "-", angka[1:]
	}

	// sisipkan titik setiap tiga digit dari kanan
	for i := len(angka) - 3; i > 0; i -= 3 {
		angka = angka[:i] + "." + angka[i:]
	}
	return tanda + "Rp " + angka
}

// Baris: satu transaksi yang siap ditampilkan
type Baris struct {
	ID     int
	Nama   string
	Jumlah string
	Kelas  string // "masuk" atau "keluar", untuk warna
}

// KeBaris dipakai bersama Map
func KeBaris(t Transaksi) Baris {
	kelas := "masuk"
	if Pengeluaran(t) {
		kelas = "keluar"
	}
	return Baris{ID: t.ID, Nama: t.Nama, Jumlah: Rupiah(t.Jumlah), Kelas: kelas}
}
