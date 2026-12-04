# Panduan Presentasi: Pencatat Keuangan

## Kalimat pembuka

> Ini aplikasi web pencatat keuangan dengan Go. Perhitungannya ditulis sebagai
> fungsi murni, dan efek samping (web dan file) dipisahkan.

## Susunan file

| File | Isi | Jenis |
|---|---|---|
| `fungsional.go` | `Filter`, `Map`, `Reduce`, `Semua` | fungsi umum, murni |
| `transaksi.go` | validasi, filter, tambah, hapus, saldo, format | murni |
| `penyimpanan.go` | baca dan tulis JSON | efek samping |
| `handler.go` | halaman web, Undo | efek samping |
| `main.go` | memuat data dan menyalakan server | efek samping |

## Urutan demo (sekitar 3 menit)

1. Jalankan `go run .` lalu buka http://localhost:8080.
2. Tambah satu pemasukan dan dua pengeluaran. Tunjukkan saldo berubah (**Reduce**).
3. Cari nama dan pilih jenis sekaligus (**Filter, closure, komposisi**).
4. Hapus satu transaksi, lalu tekan **Undo** (**immutability**).
5. Isi jumlah `0`. Muncul pesan error (**error handling**). Tekan tombol Back.
6. Matikan server, nyalakan lagi. Data masih ada (**side effect: file**).
7. Jalankan `go test -v` (**fungsi murni mudah diuji**).

## Materi yang dipakai

### 1. First-Class Function
Fungsi diperlakukan seperti nilai biasa. Di `Saring`, fungsi disimpan dalam slice:

```go
var syarat []func(Transaksi) bool
syarat = append(syarat, Pemasukan)
```

### 2. Higher Order Function
Fungsi yang menerima atau mengembalikan fungsi.

```go
Filter(s, Pengeluaran)   // menerima fungsi
NamaMengandung("makan")  // mengembalikan fungsi
```

### 3. Fungsi Anonim dan Closure
Fungsi anonim tidak punya nama. Closure mengingat variabel dari luar dirinya.

```go
return Filter(s, func(t Transaksi) bool {
    return t.ID != id   // id diingat dari fungsi Hapus
})
```

### 4. Fungsi Murni dan Side Effect
- **Murni:** `Saldo(s)` selalu memberi hasil sama untuk input sama, tanpa mengubah apa pun.
- **Side effect:** `Simpan` menulis file, `tambah` membalas permintaan web.

### 5. Immutability
`Tambah` tidak mengubah daftar lama, tetapi membuat daftar baru:

```go
return append(slices.Clone(s), t)
```

Karena versi lama tetap utuh, **Undo** cukup menyimpan lalu memakainya kembali.

### 6. Map, Filter, Reduce

| Fungsi | Tugas | Dipakai di |
|---|---|---|
| `Map` | mengubah tiap elemen | `Transaksi` menjadi `Baris` untuk ditampilkan |
| `Filter` | memilih elemen | pencarian, jenis, hapus |
| `Reduce` | menjadikan satu nilai | `Saldo`, mencari ID terbesar |

### 7. Error Handling
`BuatTransaksi` mengembalikan error sebagai nilai, lalu pemanggil memeriksanya:

```go
t, err := BuatTransaksi(nama, jumlah)
if err != nil { ... }
```

### 8. Desain Pola Fungsional
- **Komposisi:** `Semua` menggabungkan beberapa syarat menjadi satu.
- **Middleware:** `logging` membungkus handler untuk menambah pencatatan.
- **Pemisahan:** logika murni di tengah, efek samping di pinggir.

## Pertanyaan yang mungkin muncul

**Mengapa pakai `slices.Clone`?**
`append` bisa memakai ulang memori slice lama. Dengan menyalin dulu, versi lama
yang disimpan untuk Undo pasti tidak ikut berubah.

**Apa beda higher order function dan closure?**
Higher order function dilihat dari parameter atau hasilnya yang berupa fungsi.
Closure dilihat dari fungsi yang mengingat variabel luar. `NamaMengandung`
adalah higher order function yang mengembalikan closure.

**Apakah `Rupiah` murni, padahal variabelnya berubah di dalam loop?**
Ya. Yang berubah hanya variabel lokal, tidak terlihat dari luar fungsi.

**Untuk apa `sync.Mutex`?**
Server Go melayani permintaan secara bersamaan. Mutex mencegah data diubah dua
permintaan sekaligus. Ini pengaman, bukan functional concurrency.

**Mengapa rekursi dan functional concurrency tidak dipakai?**
Aplikasi sekecil ini tidak membutuhkannya. Loop lebih jelas, dan perhitungannya
terlalu ringan untuk dibagi ke beberapa goroutine.

**Apakah Go bahasa fungsional?**
Bukan sepenuhnya. Go multi-paradigma: mendukung fungsi sebagai nilai dan
closure, tetapi immutability harus dijaga sendiri oleh pemrogram.

**Apa kelemahan aplikasi ini?**
Riwayat Undo hilang saat server mati, data disimpan di satu file, dan hanya
untuk satu pengguna.
