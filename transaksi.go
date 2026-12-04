package main

import (
	"errors"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Semua fungsi di file ini adalah FUNGSI MURNI: hasilnya hanya bergantung
// pada input, dan tidak mengubah apa pun di luar fungsi.

// MaksJumlah: batas nilai satu transaksi (Rp 1 triliun)
const MaksJumlah = 1_000_000_000_000

// FormatTanggal adalah bentuk tanggal yang dikirim <input type="date">
const FormatTanggal = "2006-01-02"

// DaftarKategori: pilihan kategori untuk pengeluaran
var DaftarKategori = []string{"Makanan", "Transportasi", "Pendidikan", "Belanja", "Hiburan", "Tagihan", "Lainnya"}

type Transaksi struct {
	ID       int
	Nama     string
	Jumlah   int    // negatif = pengeluaran
	Tanggal  string // tahun-bulan-hari; kosong pada data lama
	Kategori string // hanya untuk pengeluaran
}

// ---------- Validasi (ERROR HANDLING: error dikembalikan sebagai nilai) ----------

// BuatTransaksi memeriksa input form
func BuatTransaksi(nama, jumlah, tanggal, kategori string) (Transaksi, error) {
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

	if _, err := time.Parse(FormatTanggal, tanggal); err != nil {
		return Transaksi{}, errors.New("tanggal tidak valid")
	}

	switch {
	case n > 0:
		kategori = "" // pemasukan tidak memakai kategori
	case kategori == "":
		kategori = "Lainnya"
	case !slices.Contains(DaftarKategori, kategori):
		return Transaksi{}, errors.New("kategori tidak dikenal")
	}

	return Transaksi{Nama: nama, Jumlah: n, Tanggal: tanggal, Kategori: kategori}, nil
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

// Ganti menghasilkan daftar baru; transaksi dengan ID yang sama diganti
func Ganti(s []Transaksi, baru Transaksi) []Transaksi {
	return Map(s, func(t Transaksi) Transaksi {
		if t.ID == baru.ID {
			return baru
		}
		return t
	})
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

// NamaKategori: pemasukan tanpa kategori, pengeluaran lama dianggap "Lainnya"
func NamaKategori(t Transaksi) string {
	switch {
	case !Pengeluaran(t):
		return ""
	case t.Kategori == "":
		return "Lainnya"
	}
	return t.Kategori
}

// TanggalTampil: "2026-12-04" menjadi "04/12/2026"
func TanggalTampil(tanggal string) string {
	t, err := time.Parse(FormatTanggal, tanggal)
	if err != nil {
		return "-"
	}
	return t.Format("02/01/2006")
}

// Baris: satu transaksi yang siap ditampilkan
type Baris struct {
	ID       int
	Nama     string
	Jumlah   string
	Kelas    string // "masuk" atau "keluar", untuk warna
	Tanggal  string
	Kategori string
	Isi      Transaksi // nilai asli, untuk mengisi formulir edit
}

// KeBaris dipakai bersama Map
func KeBaris(t Transaksi) Baris {
	kelas := "masuk"
	if Pengeluaran(t) {
		kelas = "keluar"
	}
	return Baris{
		ID:       t.ID,
		Nama:     t.Nama,
		Jumlah:   Rupiah(t.Jumlah),
		Kelas:    kelas,
		Tanggal:  TanggalTampil(t.Tanggal),
		Kategori: NamaKategori(t),
		Isi:      t,
	}
}
