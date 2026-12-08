package main

import (
	"cmp"
	"maps"
	"slices"
	"strconv"
	"time"
)

type Batang struct {
	Label  string
	Nilai  string
	Persen int
	Kelas  string
}

func panjang(nilai, terbesar int) int {
	if nilai == 0 {
		return 0
	}
	return max(1, nilai*100/terbesar)
}

func PerKategori(s []Transaksi) []Batang {
	jumlah := Reduce(Filter(s, Pengeluaran), map[string]int{}, func(m map[string]int, t Transaksi) map[string]int {
		m[NamaKategori(t)] -= t.Jumlah
		return m
	})

	kategori := slices.SortedFunc(maps.Keys(jumlah), func(a, b string) int {
		return cmp.Or(cmp.Compare(jumlah[b], jumlah[a]), cmp.Compare(a, b))
	})
	total := -Saldo(Filter(s, Pengeluaran))

	return Map(kategori, func(k string) Batang {
		porsi := strconv.Itoa(jumlah[k] * 100 / total)
		return Batang{
			Label:  k,
			Nilai:  Rupiah(jumlah[k]) + " (" + porsi + "%)",
			Persen: panjang(jumlah[k], jumlah[kategori[0]]),
			Kelas:  "keluar",
		}
	})
}

type Bulan struct {
	Nama          string
	Masuk, Keluar Batang
}

var namaBulan = [...]string{"Januari", "Februari", "Maret", "April", "Mei", "Juni",
	"Juli", "Agustus", "September", "Oktober", "November", "Desember"}

func Bertanggal(t Transaksi) bool {
	_, err := time.Parse(FormatTanggal, t.Tanggal)
	return err == nil
}

func PerBulan(s []Transaksi) []Bulan {
	kelompok := Reduce(Filter(s, Bertanggal), map[string][]Transaksi{}, func(m map[string][]Transaksi, t Transaksi) map[string][]Transaksi {
		m[t.Tanggal[:7]] = append(m[t.Tanggal[:7]], t)
		return m
	})

	kunci := slices.Sorted(maps.Keys(kelompok))
	kunci = kunci[max(0, len(kunci)-6):]

	masuk := func(k string) int { return Saldo(Filter(kelompok[k], Pemasukan)) }
	keluar := func(k string) int { return -Saldo(Filter(kelompok[k], Pengeluaran)) }
	terbesar := Reduce(kunci, 0, func(m int, k string) int {
		return max(m, masuk(k), keluar(k))
	})

	return Map(kunci, func(k string) Bulan {
		w, _ := time.Parse("2006-01", k)
		return Bulan{
			Nama:   namaBulan[w.Month()-1] + " " + strconv.Itoa(w.Year()),
			Masuk:  Batang{"Pemasukan", Rupiah(masuk(k)), panjang(masuk(k), terbesar), "masuk"},
			Keluar: Batang{"Pengeluaran", Rupiah(keluar(k)), panjang(keluar(k), terbesar), "keluar"},
		}
	})
}
