# TUBES-AKA
# Perkalian Matriks pada Jaringan Transportasi

Perbandingan efisiensi **algoritma iteratif O(n³)** vs **algoritma rekursif Strassen O(n^log₂7)** untuk perkalian matriks, dengan studi kasus *Transportasi & Jaringan Jalan*.

Tugas Besar **Analisis Kompleksitas Algoritma** — Semester Ganjil 2026/2027

**Anggota kelompok:**
- Affan Mangi Layana - 103012500368
- Khaylila Ahzaria Putri Surindra - 103012530035

---

## Deskripsi Singkat

Sebuah kota dibagi menjadi *n* zona. Dua matriks keterhubungan berukuran *n × n* menyatakan hubungan antarzona:

- **Matriks A**: keterhubungan antarzona lewat satu moda transportasi.
- **Matriks B**: keterhubungan antarzona lewat moda lain.
- Nilai `1` berarti terhubung, `0` berarti tidak terhubung.

Keterhubungan gabungan dihitung dengan perkalian matriks **C = A × B**, dengan `C[i][j]` = banyaknya jalur zona *i* → *k* → *j* yang memakai dua moda. Semakin banyak zona, semakin berat perhitungannya, sehingga efisiensi algoritma menjadi penting.

**Ukuran input:** *n* = jumlah zona = ordo matriks. **Operasi dasar:** satu perkalian angka `A[i][k] * B[k][j]`.

## Algoritma

| | Iteratif (standar) | Rekursif (Strassen) |
|---|---|---|
| Ide | 3 loop bersarang | Pecah matriks menjadi 4 blok, 7 perkalian (bukan 8) |
| Relasi | T(n) = n·n·n | T(n) = 7·T(n/2) + c·n² |
| Kompleksitas waktu | **O(n³)** | **Θ(n^2,807)** |
| Ruang tambahan | O(1) | O(n²) |

Catatan implementasi: Strassen membutuhkan *n* berupa pangkat 2. Untuk *n* lain, matriks diberi padding nol, lalu hasilnya dipotong kembali.

### Perhitungan manual singkat

- **Iteratif:** tiga loop masing-masing berjalan *n* kali, isi loop terdalam 1 perkalian, sehingga T(n) = n³. Untuk n = 4 ada 64 perkalian.
- **Strassen:** pohon rekursi untuk n = 4 memiliki 1 → 7 → 49 masalah, jadi 49 perkalian. Untuk n = 2ᵏ banyak perkaliannya 7ᵏ = n^log₂7. Dengan Teorema Master (a = 7, b = 2, log₂7 ≈ 2,807 > 2) didapat Θ(n^2,807).

| n | Iteratif (n³) | Strassen (7ᵏ) |
|---|---|---|
| 2 | 8 | 7 |
| 4 | 64 | 49 |
| 8 | 512 | 343 |
| 16 | 4.096 | 2.401 |
| 512 | 134.217.728 | 40.353.607 |

## Fitur Aplikasi

1. Antarmuka web utama.
2. Pilihan algoritma: iteratif dan/atau rekursif.
3. Input ukuran *n* satu per satu (1 sampai 256), ditambah pengaturan *threshold* Strassen (1 = Strassen murni; contoh 64 = blok ≤ 64 dikerjakan secara iteratif, yaitu versi hibrid).
4. Tabel **histori** running time (ms): setiap pengukuran ditambahkan sebagai baris baru (tidak menimpa yang lama), lengkap dengan jam, n, threshold, rasio waktu, dan pengecekan apakah hasil kedua algoritma sama. Histori tetap ada saat halaman di-refresh selama server berjalan, dan bisa dihapus dengan tombol *Hapus histori*.
5. Grafik running time (skala logaritmik atau linear) yang diperbarui setiap ada pengukuran baru.

Matriks A dan B dibangkitkan otomatis berisi 0/1 acak (kepadatan 30%, seed tetap sehingga hasil dapat diulang).

## Struktur Proyek
```

## Catatan Kode

- `StandardMultiply` (iteratif): tiga loop, hasil langsung dijumlahkan ke `c[i][j]`.
- `StrassenMultiply(a, b, n, threshold)` (rekursif): divide (4 kuadran), conquer (P1 sampai P7), combine (C11 sampai C22). Bila `n <= threshold`, memakai `StandardMultiply`.
- `Rekursif` memberi padding nol agar n menjadi pangkat 2, lalu memanggil `StrassenMultiply`.
- Fungsi algoritma tidak memakai fungsi bawaan `copy`, `len`, atau `append` (penyalinan dengan perulangan manual). Satu-satunya fungsi bawaan yang tersisa adalah `make` di `NewMatrix` untuk mengalokasikan memori.
- Endpoint: `/api/run?n=..&th=..&it=1&re=1` (tambah pengukuran), `/api/history` (lihat histori), `/api/reset` (hapus histori).

## Contoh Hasil Pengukuran

Hasil di bawah diambil pada satu komputer (rata-rata beberapa kali jalan). Angka di perangkat lain akan berbeda, tetapi pola perbandingannya serupa. Dengan threshold 64 (hibrid), Strassen mendekati atau menyamai waktu iteratif pada n = 256; coba sendiri lewat kolom threshold.

| n | Iteratif (ms) | Strassen (ms) |
|---|---|---|
| 64 | ± 0,30 | ± 36 |
| 128 | ± 2,4 | ± 295 |
| 256 | ± 20 | ± 1.932 |

## Analisis Singkat

- Secara asimtotik, Strassen O(n^2,807) tumbuh lebih lambat daripada iteratif O(n³), dan penghematan jumlah perkalian membesar seiring *n* (3,3× lebih sedikit pada n = 512).
- Namun untuk *n* ≤ 256, iteratif terukur jauh lebih cepat. Strassen memiliki konstanta besar: 18 penjumlahan matriks per level, pembuatan submatriks, rekursi sampai n = 1, dan padding.
- Bila penjumlahan ikut dihitung, Strassen baru memakai operasi lebih sedikit pada *n* sekitar 1024 ke atas.
- **Kesimpulan:** untuk jumlah zona kecil sampai menengah, iteratif lebih tepat. Strassen layak untuk *n* sangat besar, idealnya dengan versi hibrid yang memakai batas ukuran blok.

## Referensi

- OpenStreetMap Indonesia — https://www.openstreetmap.org
- Kaggle, *Uber Pickups in New York City* — https://www.kaggle.com/datasets/fivethirtyeight/uber-pickups-in-new-york-city
- Strassen, V. (1969). *Gaussian elimination is not optimal*. Numerische Mathematik, 13, 354–356.
