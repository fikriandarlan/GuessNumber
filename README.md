# 🎯 TebakAngka

**TebakAngka** adalah permainan tebak angka berbasis web yang dibuat menggunakan **Go (Golang)**. Aplikasi memilih angka rahasia dari **1 hingga 100** untuk setiap sesi pemain. Pemain kemudian menebak angka tersebut dan menerima petunjuk apakah tebakannya terlalu kecil, terlalu besar, atau benar.

## ✨ Fitur

- 🎲 Angka rahasia acak antara **1–100**.
- 🔎 Petunjuk untuk tebakan yang terlalu kecil atau terlalu besar.
- ✅ Pesan keberhasilan saat angka berhasil ditebak.
- 🔄 Tombol **Reset Game** / **Main Lagi** untuk memulai permainan baru.
- 🆔 Identifikasi sesi menggunakan cookie `session_id`.
- 🎨 Antarmuka web responsif dengan HTML, CSS, dan template bawaan Go.
- ⚙️ Port server dapat diatur melalui variabel lingkungan `PORT` (default: `8080`).

## 🛠️ Teknologi

- **Go** — server HTTP dan logika permainan.
- **HTML Template** — tampilan permainan.
- **CSS** — desain antarmuka.

## 📋 Persyaratan

- **Go 1.26.1** sesuai versi yang tercantum di `go.mod`.
- Browser modern.
- Git (opsional, untuk melakukan clone).

## 🚀 Menjalankan aplikasi

### 1. Clone repositori

```bash
git clone https://github.com/fikriandarlan/TebakAngka.git
cd TebakAngka
```

### 2. Jalankan server

```bash
go run .
```

Buka browser ke:

**http://localhost:8080**

> Pastikan perintah dijalankan dari direktori proyek agar berkas `static/style.css` dapat ditemukan.

### Menggunakan port lain (opsional)

**Windows PowerShell:**

```powershell
$env:PORT = "3000"
go run .
```

**Linux / macOS:**

```bash
PORT=3000 go run .
```

Kemudian buka **http://localhost:3000**.

> Dukungan variabel `PORT` merupakan bagian dari perbaikan pada branch `fix/configurable-port`. Jika kamu menggunakan branch `main` sebelum PR perbaikan tersebut di-merge, server masih menggunakan port `8080`.

## 🎮 Cara bermain

1. Buka aplikasi melalui browser.
2. Masukkan angka **1 sampai 100** pada kolom tebakan.
3. Klik tombol **Tebak!**.
4. Ikuti petunjuk **terlalu kecil** atau **terlalu besar** hingga tebakan benar.
5. Gunakan **Reset Game** atau **Main Lagi** untuk memulai permainan baru.

## 📁 Struktur proyek

```text
TebakAngka/
├── LICENSE
├── README.md
├── go.mod
├── main.go
└── static/
    └── style.css
```

| File / folder | Fungsi |
| --- | --- |
| `main.go` | HTTP server, pengelolaan sesi, logika tebak angka, dan HTML template. |
| `go.mod` | Informasi modul dan versi Go. |
| `static/style.css` | Styling antarmuka permainan. |
| `LICENSE` | Informasi lisensi repositori. |

## 📝 Catatan teknis

- Angka rahasia tersimpan **sementara di memori server** dan terhubung dengan ID sesi dari cookie.
- Data permainan **tidak menggunakan database** dan akan hilang ketika proses server berhenti.
- Aplikasi ditujukan sebagai proyek pembelajaran/pengembangan; penanganan sesi dan konkurensi masih dapat ditingkatkan.

## 🤝 Kontribusi

Perubahan dapat diajukan melalui branch terpisah dan **Pull Request**. Jelaskan tujuan perubahan dan lakukan pengujian sebelum mengajukan merge.

## 👨‍💻 Pengembang

Dibuat oleh **[Fikri Andarlan](https://github.com/fikriandarlan)**.
