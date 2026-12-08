package main

import (
	"html/template"
	"log"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

const fileData = "transaksi.json"

var (
	mu      sync.Mutex
	data    []Transaksi
	riwayat [][]Transaksi
	tmpl    = template.Must(template.New("home.html").
		Funcs(template.FuncMap{"kategori": func() []string { return DaftarKategori }}).
		ParseFiles("templates/home.html"))
)

func home(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	salinan := slices.Clone(data)
	bisaUndo := len(riwayat) > 0
	mu.Unlock()

	jenis := r.URL.Query().Get("jenis")
	cari := strings.TrimSpace(r.URL.Query().Get("cari"))

	pemasukan := Filter(salinan, Pemasukan)
	pengeluaran := Filter(salinan, Pengeluaran)

	err := tmpl.Execute(w, map[string]any{
		"Saldo":     Rupiah(Saldo(salinan)),
		"Total":     len(salinan),
		"Masuk":     Rupiah(Saldo(pemasukan)),
		"JmlMasuk":  len(pemasukan),
		"Keluar":    Rupiah(-Saldo(pengeluaran)),
		"JmlKeluar": len(pengeluaran),
		"Daftar":    Map(Saring(salinan, jenis, cari), KeBaris),
		"Jenis":     jenis,
		"Cari":      cari,
		"BisaUndo":  bisaUndo,

		"Baru":         Transaksi{Tanggal: time.Now().Format(FormatTanggal)},
		"PerKategori":  PerKategori(salinan),
		"PerBulan":     PerBulan(salinan),
		"TanpaTanggal": len(salinan) - len(Filter(salinan, Bertanggal)),
	})
	if err != nil {
		log.Println(err)
	}
}

func ubah(f func([]Transaksi) []Transaksi) error {
	mu.Lock()
	defer mu.Unlock()

	baru := f(data)
	if err := Simpan(fileData, baru); err != nil {
		return err
	}

	riwayat = append(riwayat, data)
	data = baru
	return nil
}

func dariForm(r *http.Request) (Transaksi, error) {
	return BuatTransaksi(r.FormValue("nama"), r.FormValue("jumlah"), r.FormValue("tanggal"), r.FormValue("kategori"))
}

func tambah(w http.ResponseWriter, r *http.Request) {
	t, err := dariForm(r)
	if err != nil {
		http.Error(w, "input tidak valid: "+err.Error(), http.StatusBadRequest)
		return
	}

	selesai(w, r, ubah(func(s []Transaksi) []Transaksi {
		return Tambah(s, t)
	}))
}

func edit(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.FormValue("id"))
	if err != nil || !ada(id) {
		http.Error(w, "id tidak valid", http.StatusBadRequest)
		return
	}
	t, err := dariForm(r)
	if err != nil {
		http.Error(w, "input tidak valid: "+err.Error(), http.StatusBadRequest)
		return
	}
	t.ID = id

	selesai(w, r, ubah(func(s []Transaksi) []Transaksi {
		return Ganti(s, t)
	}))
}

func ada(id int) bool {
	mu.Lock()
	defer mu.Unlock()
	return slices.ContainsFunc(data, func(t Transaksi) bool { return t.ID == id })
}

func hapus(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.FormValue("id"))
	if err != nil {
		http.Error(w, "id tidak valid", http.StatusBadRequest)
		return
	}

	selesai(w, r, ubah(func(s []Transaksi) []Transaksi {
		return Hapus(s, id)
	}))
}

func undo(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()

	var err error
	if n := len(riwayat); n > 0 {
		if err = Simpan(fileData, riwayat[n-1]); err == nil {
			data, riwayat = riwayat[n-1], riwayat[:n-1]
		}
	}
	selesai(w, r, err)
}

func selesai(w http.ResponseWriter, r *http.Request, err error) {
	if err != nil {
		log.Println(err)
		http.Error(w, "gagal menyimpan data", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func logging(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		log.Println(r.Method, r.URL.Path)
		next(w, r)
	}
}
