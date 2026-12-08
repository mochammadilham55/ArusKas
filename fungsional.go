package main

func Filter[T any](s []T, syarat func(T) bool) []T {
	var hasil []T
	for _, v := range s {
		if syarat(v) {
			hasil = append(hasil, v)
		}
	}
	return hasil
}

func Map[T, U any](s []T, ubah func(T) U) []U {
	var hasil []U
	for _, v := range s {
		hasil = append(hasil, ubah(v))
	}
	return hasil
}

func Reduce[T, A any](s []T, awal A, gabung func(A, T) A) A {
	for _, v := range s {
		awal = gabung(awal, v)
	}
	return awal
}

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
