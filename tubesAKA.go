// Tubes AKA - Perkalian Matriks pada Jaringan Transportasi
// Iteratif (StandardMultiply) O(n^3) vs Rekursif (StrassenMultiply) O(n^log2(7))
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Matrix = matriks n x n, yaitu slice berisi baris-baris bilangan bulat
type Matrix [][]int

// NewMatrix membuat matriks n x n yang semua isinya 0
func NewMatrix(n int) Matrix {
	var m Matrix // matriks hasil
	var i int    // penunjuk baris

	m = make(Matrix, n)
	for i = 0; i < n; i++ {
		m[i] = make([]int, n)
	}
	return m
}

// generate membuat matriks n x n berisi 0/1 secara acak (seed tetap agar hasil bisa diulang)
func generate(n int, seed uint32) Matrix {
	var m Matrix // matriks hasil
	var s uint32 // bilangan acak berjalan
	var i, j int // i = baris, j = kolom

	m = NewMatrix(n)
	s = seed
	for i = 0; i < n; i++ {
		for j = 0; j < n; j++ {
			s = s*1664525 + 1013904223
			if float64(s)/4294967296.0 < 0.3 { // peluang 30% bernilai 1
				m[i][j] = 1
			}
		}
	}
	return m
}

// ---------- ALGORITMA ITERATIF: 3 loop bersarang, O(n^3) ----------
// Tanpa fungsi bawaan/library: hanya perulangan, penjumlahan, dan perkalian.
// n = ukuran matriks (diberikan sebagai parameter)
func StandardMultiply(a, b Matrix, n int) Matrix {
	var c Matrix    // matriks hasil
	var i, j, k int // i = baris a, j = kolom b, k = indeks yang dijumlahkan

	c = NewMatrix(n)
	for i = 0; i < n; i++ {
		for j = 0; j < n; j++ {
			// NewMatrix sudah mengisi 0, jadi hasil langsung dijumlahkan ke c[i][j]
			for k = 0; k < n; k++ {
				c[i][j] += a[i][k] * b[k][j]
			}
		}
	}
	return c
}

// addMatrix menghitung x + y untuk matriks berukuran n x n
func addMatrix(x, y Matrix, n int) Matrix {
	var r Matrix // matriks hasil
	var i, j int // i = baris, j = kolom

	r = NewMatrix(n)
	for i = 0; i < n; i++ {
		for j = 0; j < n; j++ {
			r[i][j] = x[i][j] + y[i][j]
		}
	}
	return r
}

// subMatrix menghitung x - y untuk matriks berukuran n x n
func subMatrix(x, y Matrix, n int) Matrix {
	var r Matrix // matriks hasil
	var i, j int // i = baris, j = kolom

	r = NewMatrix(n)
	for i = 0; i < n; i++ {
		for j = 0; j < n; j++ {
			r[i][j] = x[i][j] - y[i][j]
		}
	}
	return r
}

// ---------- ALGORITMA REKURSIF: Strassen, T(n)=7T(n/2)+O(n^2) => O(n^2.807) ----------
// StrassenMultiply mengalikan a dan b berukuran n x n (n harus pangkat 2).
// threshold: bila n <= threshold, dikerjakan dengan StandardMultiply (threshold 1 = Strassen murni).
// Tanpa fungsi bawaan/library: penyalinan blok dilakukan dengan perulangan manual.
func StrassenMultiply(a, b Matrix, n int, threshold int) Matrix {
	var half, i, j int                    // half = n/2, i = baris, j = kolom
	var a11, a12, a21, a22 Matrix         // 4 kuadran matriks a
	var b11, b12, b21, b22 Matrix         // 4 kuadran matriks b
	var p1, p2, p3, p4, p5, p6, p7 Matrix // 7 hasil perkalian Strassen
	var c11, c12, c21, c22 Matrix         // 4 kuadran hasil
	var c Matrix                          // matriks hasil gabungan

	if threshold < 1 {
		threshold = 1
	}

	// Base case
	if n == 1 {
		c = NewMatrix(1)
		c[0][0] = a[0][0] * b[0][0]
		return c
	}
	if n <= threshold {
		return StandardMultiply(a, b, n)
	}

	// Divide: pecah A dan B menjadi 4 kuadran berukuran (n/2) x (n/2)
	half = n / 2
	a11, a12, a21, a22 = NewMatrix(half), NewMatrix(half), NewMatrix(half), NewMatrix(half)
	b11, b12, b21, b22 = NewMatrix(half), NewMatrix(half), NewMatrix(half), NewMatrix(half)
	for i = 0; i < half; i++ {
		for j = 0; j < half; j++ {
			a11[i][j] = a[i][j]
			a12[i][j] = a[i][j+half]
			a21[i][j] = a[i+half][j]
			a22[i][j] = a[i+half][j+half]
			b11[i][j] = b[i][j]
			b12[i][j] = b[i][j+half]
			b21[i][j] = b[i+half][j]
			b22[i][j] = b[i+half][j+half]
		}
	}

	// Conquer: 7 perkalian rekursif Strassen (P1 .. P7), cara biasa butuh 8
	p1 = StrassenMultiply(addMatrix(a11, a22, half), addMatrix(b11, b22, half), half, threshold)
	p2 = StrassenMultiply(addMatrix(a21, a22, half), b11, half, threshold)
	p3 = StrassenMultiply(a11, subMatrix(b12, b22, half), half, threshold)
	p4 = StrassenMultiply(a22, subMatrix(b21, b11, half), half, threshold)
	p5 = StrassenMultiply(addMatrix(a11, a12, half), b22, half, threshold)
	p6 = StrassenMultiply(subMatrix(a21, a11, half), addMatrix(b11, b12, half), half, threshold)
	p7 = StrassenMultiply(subMatrix(a12, a22, half), addMatrix(b21, b22, half), half, threshold)

	// Combine: susun 4 kuadran hasil lalu gabungkan menjadi matriks n x n
	c11 = addMatrix(subMatrix(addMatrix(p1, p4, half), p5, half), p7, half)
	c12 = addMatrix(p3, p5, half)
	c21 = addMatrix(p2, p4, half)
	c22 = addMatrix(addMatrix(subMatrix(p1, p2, half), p3, half), p6, half)

	c = NewMatrix(n)
	for i = 0; i < half; i++ {
		for j = 0; j < half; j++ {
			c[i][j] = c11[i][j]
			c[i][j+half] = c12[i][j]
			c[i+half][j] = c21[i][j]
			c[i+half][j+half] = c22[i][j]
		}
	}
	return c
}

// padMatrix memperbesar matriks x (ukuran n) menjadi ukuran m dengan isian 0
func padMatrix(x Matrix, n, m int) Matrix {
	var r Matrix // matriks hasil padding
	var i, j int // i = baris, j = kolom

	r = NewMatrix(m)
	for i = 0; i < n; i++ {
		for j = 0; j < n; j++ {
			r[i][j] = x[i][j]
		}
	}
	return r
}

// Rekursif memanggil StrassenMultiply. Strassen butuh n pangkat 2, jadi matriks diberi padding nol lalu hasilnya dipotong lagi
func Rekursif(a, b Matrix, n int, threshold int) Matrix {
	var m, i, j int   // m = pangkat 2 terdekat, i = baris, j = kolom
	var pa, pb Matrix // a dan b setelah padding
	var r Matrix      // hasil perkalian ukuran m
	var c Matrix      // hasil akhir ukuran n

	m = 1
	for m < n {
		m = m * 2
	}
	pa = padMatrix(a, n, m)
	pb = padMatrix(b, n, m)
	r = StrassenMultiply(pa, pb, m, threshold)
	c = NewMatrix(n)
	for i = 0; i < n; i++ {
		for j = 0; j < n; j++ {
			c[i][j] = r[i][j]
		}
	}
	return c
}

// ---------- PENGUKURAN RUNNING TIME ----------

// measure menjalankan fn berulang sampai >= 30 ms, lalu mengembalikan rata-rata waktu per eksekusi (ms)
func measure(fn func() Matrix) (float64, Matrix) {
	var start time.Time       // waktu mulai
	var elapsed time.Duration // total waktu berjalan
	var reps int              // jumlah pengulangan
	var r Matrix              // hasil perkalian terakhir
	var ms float64            // rata-rata waktu (milidetik)

	start = time.Now()
	reps = 0
	for {
		r = fn()
		reps++
		elapsed = time.Since(start)
		if elapsed > 30*time.Millisecond || reps >= 2000 {
			break
		}
	}
	ms = float64(elapsed.Microseconds()) / 1000.0 / float64(reps)
	return ms, r
}

// same memeriksa apakah dua matriks isinya persis sama
func same(a, b Matrix) bool {
	var i, j int // i = baris, j = kolom

	for i = range a {
		for j = range a[i] {
			if a[i][j] != b[i][j] {
				return false
			}
		}
	}
	return true
}

// Row = satu entri histori running time (satu kali klik "Tambah")
type Row struct {
	No   int     `json:"no"`
	N    int     `json:"n"`
	Th   int     `json:"th"`
	Iter float64 `json:"iter"` // ms, -1 = tidak dijalankan
	Rec  float64 `json:"rec"`
	Same int     `json:"same"` // 1 sama, 0 beda, -1 tidak dicek
	Time string  `json:"time"` // jam pengukuran
}

// histori disimpan di memori server, jadi tetap ada walau halaman di-refresh
var history []Row = []Row{}
var mu sync.Mutex

// handleRun mengukur SATU ukuran n lalu menambahkannya ke histori
func handleRun(w http.ResponseWriter, r *http.Request) {
	var q url.Values    // parameter dari alamat permintaan
	var useI, useR bool // apakah iteratif / rekursif dipilih
	var n, th int       // n = ukuran input, th = threshold Strassen
	var err error       // kesalahan saat mengubah teks ke angka
	var row Row         // entri histori baru
	var a, b Matrix     // dua matriks yang dikalikan
	var ci, cr Matrix   // hasil iteratif dan hasil rekursif

	q = r.URL.Query()
	useI = q.Get("it") == "1"
	useR = q.Get("re") == "1"
	n, err = strconv.Atoi(strings.TrimSpace(q.Get("n")))
	if err != nil || n < 1 || n > 256 {
		http.Error(w, "Ukuran n harus bilangan bulat 1 sampai 256.", http.StatusBadRequest)
		return
	}
	if !useI && !useR {
		http.Error(w, "Pilih minimal satu algoritma.", http.StatusBadRequest)
		return
	}
	th, err = strconv.Atoi(strings.TrimSpace(q.Get("th")))
	if err != nil || th < 1 {
		th = 1
	}

	a = generate(n, 7)
	b = generate(n, 99)
	row = Row{N: n, Th: th, Iter: -1, Rec: -1, Same: -1, Time: time.Now().Format("15:04:05")}
	if useI {
		row.Iter, ci = measure(func() Matrix { return StandardMultiply(a, b, n) })
	}
	if useR {
		row.Rec, cr = measure(func() Matrix { return Rekursif(a, b, n, th) })
	}
	if useI && useR {
		row.Same = 0
		if same(ci, cr) {
			row.Same = 1
		}
	}

	mu.Lock()
	defer mu.Unlock()
	row.No = len(history) + 1
	history = append(history, row)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(history)
}

// handleHistory mengirim seluruh histori (dipakai saat halaman dibuka/refresh)
func handleHistory(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(history)
}

// handleReset menghapus seluruh histori
func handleReset(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	history = []Row{}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(history)
}

func main() {
	var alamat string // alamat web
	var err error     // kesalahan saat server dijalankan

	alamat = "http://localhost:8080"
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, page)
	})
	http.HandleFunc("/api/run", handleRun)
	http.HandleFunc("/api/history", handleHistory)
	http.HandleFunc("/api/reset", handleReset)
	fmt.Println("Server berjalan di", alamat, "(tekan Ctrl+C untuk berhenti)")

	// buka browser otomatis setelah server siap
	go func() {
		var cmd *exec.Cmd // perintah pembuka browser

		time.Sleep(500 * time.Millisecond)
		switch runtime.GOOS {
		case "windows":
			cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", alamat)
		case "darwin":
			cmd = exec.Command("open", alamat)
		default:
			cmd = exec.Command("xdg-open", alamat)
		}
		cmd.Start()
	}()

	err = http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Gagal menjalankan server:", err)
	}
}

const page = `<!DOCTYPE html>
<html lang="id"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>Perkalian Matriks: Iteratif vs Strassen</title>
<style>
:root{--bg:#f6f7fb;--card:#fff;--tx:#1b2030;--mu:#5d6475;--bd:#dde1ea;--a:#2563eb;--b:#e11d48;--ok:#15803d}
@media(prefers-color-scheme:dark){:root{--bg:#10131c;--card:#192033;--tx:#e8ebf3;--mu:#9aa3b8;--bd:#2b3550;--a:#60a5fa;--b:#fb7185;--ok:#4ade80}}
*{box-sizing:border-box}body{margin:0;background:var(--bg);color:var(--tx);font:15px/1.5 system-ui,Segoe UI,Arial,sans-serif;padding:16px}
main{max-width:920px;margin:auto}h1{font-size:1.4rem;margin:0 0 4px}p.s{color:var(--mu);margin:0 0 16px}
.card{background:var(--card);border:1px solid var(--bd);border-radius:12px;padding:16px;margin-bottom:14px}
h2{font-size:1rem;margin:0 0 10px}label{display:block;margin:6px 0}.g{display:flex;gap:12px;flex-wrap:wrap}.g>label{flex:1;min-width:180px}
input[type=text],select{width:100%;padding:8px;border:1px solid var(--bd);border-radius:8px;background:var(--bg);color:var(--tx);font:inherit}
button{background:var(--a);color:#fff;border:0;border-radius:8px;padding:10px 18px;font:inherit;cursor:pointer}button.o{background:transparent;color:var(--tx);border:1px solid var(--bd)}button:disabled{opacity:.5}
.sc{overflow:auto;max-height:340px}table{border-collapse:collapse;width:100%;min-width:560px}th,td{padding:6px 9px;border-bottom:1px solid var(--bd);text-align:right}th{position:sticky;top:0;background:var(--card)}th:first-child,td:first-child{text-align:left}
canvas{width:100%;height:auto}small{color:var(--mu)}#st{margin-left:10px;color:var(--mu)}.ok{color:var(--ok)}
</style></head><body><main>
<h1>Perkalian Matriks pada Jaringan Transportasi</h1>
<p class="s">Iteratif O(n³) vs Rekursif Strassen O(n^log₂7). Tambahkan running time satu per satu; histori selalu tersimpan.</p>
<div class="card"><h2>1. Tambah running time</h2>
<div class="g"><label>Ukuran input n (1–256)<input type="text" id="n" value="16"></label>
<label>Threshold Strassen (1 = murni)<input type="text" id="th" value="1"></label>
<label>Algoritma<br><input type="checkbox" id="it" checked> Iteratif &nbsp; <input type="checkbox" id="re" checked> Rekursif</label></div>
<small>Setiap klik menjalankan satu ukuran n dan menambahkan satu baris ke histori. Ukuran n yang sama boleh diukur lagi.</small>
<p><button id="go">Tambah running time</button> <button class="o" id="rs">Hapus histori</button><span id="st"></span></p></div>
<div class="card"><h2>2. Histori running time (ms)</h2><div class="sc"><table id="tb"><thead><tr><th>No</th><th>Jam</th><th>n</th><th>Threshold</th><th>Iteratif</th><th>Rekursif</th><th>Rekursif / Iteratif</th><th>Hasil sama?</th></tr></thead><tbody></tbody></table></div></div>
<div class="card"><h2>3. Grafik running time (skala linear)</h2>
<canvas id="cv" width="760" height="360"></canvas><small>Grafik memakai pengukuran terbaru untuk setiap nilai n, diurutkan dari n kecil ke besar.</small></div>
</main>
<script>
const $=i=>document.getElementById(i);let hist=[];
const f=v=>v<0?'–':(v<0.01?v.toFixed(5):v.toFixed(3));
function show(){const t=hist.slice().reverse();
 $('tb').tBodies[0].innerHTML=t.map(r=>'<tr><td>'+r.no+'</td><td>'+r.time+'</td><td>'+r.n+'</td><td>'+r.th+'</td><td>'+f(r.iter)+'</td><td>'+f(r.rec)+'</td><td>'+(r.iter>0&&r.rec>0?(r.rec/r.iter).toFixed(2)+'×':'–')+'</td><td>'+(r.same<0?'–':r.same?'<span class="ok">✓</span>':'✗')+'</td></tr>').join('');draw()}
async function load(){hist=await (await fetch('/api/history')).json();show()}
$('go').onclick=async()=>{const n=parseInt($('n').value);
 if(!(n>=1&&n<=256)){$('st').textContent='Isi n dengan bilangan bulat 1 sampai 256.';return}
 if(!$('it').checked&&!$('re').checked){$('st').textContent='Pilih minimal satu algoritma.';return}
 $('go').disabled=true;$('st').textContent='Menghitung n='+n+'…';
 const r=await fetch('/api/run?n='+n+'&th='+encodeURIComponent($('th').value)+'&it='+(+$('it').checked)+'&re='+(+$('re').checked));
 if(r.ok){hist=await r.json();show();$('st').textContent='Ditambahkan (n='+n+').'}else{$('st').textContent=await r.text()}
 $('go').disabled=false};
$('rs').onclick=async()=>{if(hist.length&&!confirm('Hapus seluruh histori?'))return;hist=await (await fetch('/api/reset')).json();show();$('st').textContent='Histori dihapus.'};
function draw(){const m={};hist.forEach(h=>{m[h.n]=h});const rows=Object.values(m).sort((a,b)=>a.n-b.n);
 const c=$('cv'),x=c.getContext('2d'),W=c.width,H=c.height,S=getComputedStyle(document.documentElement);
 const mu=S.getPropertyValue('--mu'),ca=S.getPropertyValue('--a'),cb=S.getPropertyValue('--b');x.clearRect(0,0,W,H);
 const L=76,R=20,T=24,B=50,pw=W-L-R,ph=H-T-B;x.font='13px sans-serif';x.fillStyle=mu;x.strokeStyle=mu;x.textAlign='center';
 if(!rows.length){x.fillText('Belum ada data. Tambahkan running time di atas.',W/2,H/2);return}
 const vals=[];rows.forEach(r=>{if(r.iter>=0)vals.push(r.iter);if(r.rec>=0)vals.push(r.rec)});
 const mx=Math.max(1e-6,...vals);
 const yy=v=>T+ph-ph*v/mx;
 for(let i=0;i<=4;i++){const y=T+ph-ph*i/4;x.globalAlpha=.25;x.beginPath();x.moveTo(L,y);x.lineTo(W-R,y);x.stroke();x.globalAlpha=1;x.textAlign='right';x.fillText((mx*i/4).toFixed(mx>10?0:2),L-6,y+4)}
 const px=i=>L+(rows.length<2?pw/2:pw*i/(rows.length-1));x.textAlign='center';rows.forEach((r,i)=>x.fillText(r.n,px(i),H-B+18));
 x.fillText('ukuran input n',L+pw/2,H-8);x.save();x.translate(14,T+ph/2);x.rotate(-Math.PI/2);x.fillText('waktu (ms)',0,0);x.restore();
 const ln=(k,col)=>{x.strokeStyle=col;x.fillStyle=col;x.lineWidth=2;x.beginPath();let st=false;rows.forEach((r,i)=>{if(r[k]<0)return;const X=px(i),Y=yy(r[k]);st?x.lineTo(X,Y):x.moveTo(X,Y);st=true});x.stroke();rows.forEach((r,i)=>{if(r[k]<0)return;x.beginPath();x.arc(px(i),yy(r[k]),4,0,7);x.fill()})};
 ln('iter',ca);ln('rec',cb);x.textAlign='left';x.fillStyle=ca;x.fillText('● Iteratif',L+10,T+4);x.fillStyle=cb;x.fillText('● Rekursif (Strassen)',L+90,T+4)}
load();
</script></body></html>`
