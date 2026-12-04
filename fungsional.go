package main

// HIGHER ORDER FUNCTION: fungsi yang menerima atau mengembalikan fungsi.
// [T any] artinya bisa dipakai untuk tipe data apa saja.

// Filter mengambil elemen yang memenuhi syarat
func Filter[T any](s []T, syarat func(T) bool) []T {
	var hasil []T
	for _, v := range s {
		if syarat(v) {
			hasil = append(hasil, v)
		}
	}
	return hasil
}

// Map mengubah setiap elemen menjadi bentuk lain
func Map[T, U any](s []T, ubah func(T) U) []U {
	var hasil []U
	for _, v := range s {
		hasil = append(hasil, ubah(v))
	}
	return hasil
}

// Reduce melipat banyak elemen menjadi satu nilai
func Reduce[T, A any](s []T, awal A, gabung func(A, T) A) A {
	for _, v := range s {
		awal = gabung(awal, v)
	}
	return awal
}

// Semua menggabungkan beberapa syarat menjadi satu syarat (logika DAN).
// Tanpa syarat, hasilnya selalu true.
func Semua[T any](daftarSyarat ...func(T) bool) func(T) bool {
	return func(v T) bool {
		for _, syarat := range daftarSyarat {
			if !syarat(v) {
				return false
			}
		}
		return true
	}
}
