package main

import (
	"errors"
	"slices"
	"strconv"
	"strings"
	"time"
)

const MaksJumlah = 1_000_000_000_000

const FormatTanggal = "2006-01-02"

var DaftarKategori = []string{"Makanan", "Transportasi", "Pendidikan", "Belanja", "Hiburan", "Tagihan", "Lainnya"}

type Transaksi struct {
	ID       int
	Nama     string
	Jumlah   int
	Tanggal  string
	Kategori string
}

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
		kategori = ""
	case kategori == "":
		kategori = "Lainnya"
	case !slices.Contains(DaftarKategori, kategori):
		return Transaksi{}, errors.New("kategori tidak dikenal")
	}

	return Transaksi{Nama: nama, Jumlah: n, Tanggal: tanggal, Kategori: kategori}, nil
}

func Pemasukan(t Transaksi) bool {
	return t.Jumlah > 0
}

func Pengeluaran(t Transaksi) bool {
	return t.Jumlah < 0
}

func NamaMengandung(kata string) func(Transaksi) bool {
	kata = strings.ToLower(kata)
	return func(t Transaksi) bool {
		return strings.Contains(strings.ToLower(t.Nama), kata)
	}
}

func Saring(s []Transaksi, jenis, kata string) []Transaksi {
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

func Tambah(s []Transaksi, t Transaksi) []Transaksi {
	idTerbesar := Reduce(s, 0, func(m int, x Transaksi) int {
		return max(m, x.ID)
	})
	t.ID = idTerbesar + 1
	return append(slices.Clone(s), t)
}

func Ganti(s []Transaksi, baru Transaksi) []Transaksi {
	return Map(s, func(t Transaksi) Transaksi {
		if t.ID == baru.ID {
			return baru
		}
		return t
	})
}

func Hapus(s []Transaksi, id int) []Transaksi {
	return Filter(s, func(t Transaksi) bool {
		return t.ID != id
	})
}

func Saldo(s []Transaksi) int {
	return Reduce(s, 0, func(total int, t Transaksi) int {
		return total + t.Jumlah
	})
}

func Rupiah(n int) string {
	angka := strconv.Itoa(n)
	tanda := ""
	if n < 0 {
		tanda, angka = "-", angka[1:]
	}

	for i := len(angka) - 3; i > 0; i -= 3 {
		angka = angka[:i] + "." + angka[i:]
	}
	return tanda + "Rp " + angka
}

func NamaKategori(t Transaksi) string {
	switch {
	case !Pengeluaran(t):
		return ""
	case t.Kategori == "":
		return "Lainnya"
	}
	return t.Kategori
}

func TanggalTampil(tanggal string) string {
	t, err := time.Parse(FormatTanggal, tanggal)
	if err != nil {
		return "-"
	}
	return t.Format("02/01/2006")
}

type Baris struct {
	ID       int
	Nama     string
	Jumlah   string
	Kelas    string
	Tanggal  string
	Kategori string
	Isi      Transaksi
}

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
