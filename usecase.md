# QR Generator — Use Cases

## 1. Jenis QR Code

### 1.1 Website / URL
Menyimpan tautan ke halaman web. Saat dipindai, browser terbuka langsung ke URL tersebut.
- *Contoh:* https://example.com

### 1.2 Teks (Plain Text)
Menyimpan teks bebas yang langsung tampil saat dipindai. Tidak perlu koneksi internet.
- *Contoh:* "Selamat datang di toko kami!"

### 1.3 WiFi
Menyimpan credential jaringan WiFi (SSID, password, tipe enkripsi). Scan langsung connect.
- *Contoh:* SSID=GuestWiFi, password=12345678, WPA2

### 1.4 WhatsApp
Membuka chat WhatsApp dengan nomor tujuan. Bisa pakai wa.me link.
- *Contoh:* https://wa.me/6281234567890

### 1.5 Email
Membuka aplikasi email dengan alamat tujuan, subjek, dan body yang sudah terisi.
- *Contoh:* mailto:hello@example.com?subject=Halo&body=Pesan

### 1.6 Telepon (Phone)
Menyimpan nomor telepon. Saat dipindai di HP, langsung membuka dialer.
- *Contoh:* tel:+6281234567890

### 1.7 SMS
Membuka aplikasi SMS dengan nomor dan pesan terisi.
- *Contoh:* sms:+6281234567890?body=Halo

### 1.8 vCard / MECARD
Menyimpan kontak (nama, telepon, email, alamat, website, dll). Scan langsung simpan ke buku alamat.
- *Contoh:*
```
MECARD:N:Doe,John;TEL:+123456;EMAIL:john@example.com;URL:https://example.com;;
```

### 1.9 Lokasi (Geo / Location)
Menyimpan koordinat latitude/longitude. Membuka Google Maps atau peta default.
- *Contoh:* geo:-6.2088,106.8456

### 1.10 Event / Kalender
Menyimpan detail acara (judul, tanggal, lokasi, deskripsi). Scan langsung tambah ke kalender.
- *Contoh format:* iCalendar / VCALENDAR
```
BEGIN:VEVENT
SUMMARY:Rapat Tim
DTSTART:20250715T090000
DTEND:20250715T100000
LOCATION:Ruang A
END:VEVENT
```

### 1.11 PDF
Tautan ke file PDF (bisa di-host atau diupload). Scan langsung buka/download PDF.
- *Contoh:* https://example.com/brosur.pdf

### 1.12 Gambar (Image)
Tautan ke file gambar. Scan langsung tampilkan gambar.
- *Contoh:* https://example.com/foto.jpg

### 1.13 Video
Tautan ke video (YouTube, Vimeo, atau file MP4). Scan langsung putar video.
- *Contoh:* https://youtube.com/watch?v=xxxx

## 2. Fitur Tambahan

### 2.1 Download PNG
Ekspor QR code sebagai gambar PNG (raster). Cocok untuk media sosial, web, dan penggunaan digital.

### 2.2 Download SVG
Ekspor QR code sebagai SVG (vektor). Cocok untuk cetak resolusi tinggi, tidak pecah saat diperbesar.

### 2.3 Download PDF
Ekspor QR code sebagai PDF. Cocok untuk dokumen cetak, brosur, poster.

### 2.4 Ubah Warna QR
Kustomisasi warna foreground (modul QR) dan background. Bisa warna solid atau gradien.
- *Misal:* QR biru dengan background putih, atau QR hitam dengan background transparan.

### 2.5 Tambahkan Logo di Tengah
Sisipkan gambar logo di tengah QR code. Library harus mendukung logo embedding dengan memperhitungkan ECC budget agar QR tetap terbaca.

### 2.6 Ubah Ukuran QR
Atur dimensi QR code dalam piksel (misal: 256×256, 512×512, 1024×1024).

### 2.7 Pilihan Error Correction Level
Empat level koreksi error:
| Level | Recovery | Cocok Untuk |
|-------|----------|-------------|
| L (Low) | ~7% | High density, logo kecil |
| M (Medium) | ~15% | Keseimbangan ukuran & recovery |
| Q (Quartile) | ~25% | Cetak dengan logo |
| H (High) | ~30% | Logo besar, kondisi scan buruk |

### 2.8 Riwayat QR (History)
Menyimpan daftar QR code yang pernah dibuat: konten, tipe, tanggal, format download. Memudahkan re-download atau edit ulang.

### 2.9 Favorit
Tandai QR code tertentu sebagai favorit untuk akses cepat. Filter/tampilkan hanya favorit di riwayat.

### 2.10 Salin Link / Copy Link
Salin tautan QR (untuk dynamic QR) atau salin data mentah yang di-encode ke clipboard.

### 2.11 Bagikan Langsung (Share)
Integrasi dengan native share (Web Share API) atau salin tautan + QR image untuk dibagikan ke WhatsApp, email, media sosial, dll.

## 3. Library Golang yang Relevan

| Library | Fitur Unggulan |
|---------|----------------|
| [skip2/go-qrcode](https://github.com/skip2/go-qrcode) | Paling populer, PNG output, sederhana |
| [yeqown/go-qrcode](https://github.com/yeqown/go-qrcode) | Logo, warna, custom shape, halftone, WebAssembly |
| [piglig/go-qr](https://github.com/piglig/go-qr) | Native, zero-dependency, PNG/SVG, logo, structured payloads (WiFi, vCard, email, SMS, tel, geo), concurrent batch |
| [boombuler/barcode](https://github.com/boombuler/barcode) | QR + barcode (Code128, EAN, dll), flexible scaling |
| [os-gomod/qrcode](https://github.com/os-gomod/qrcode) | 30+ payload types, 5 output formats, gradient, transparency, logo |

## 4. Arsitektur Aplikasi Web (Rekomendasi)

```
┌─────────────────┐     ┌──────────────────┐     ┌──────────────┐
│  Frontend (UI)   │────▶│  Backend (Golang) │────▶│  QR Library   │
│  React / Vue     │     │  Gin / Echo       │     │  go-qrcode    │
│                  │◀────│                   │◀────│               │
└─────────────────┘     └──────────────────┘     └──────────────┘
                                │
                    ┌───────────┴───────────┐
                    │                       │
              ┌──────────┐          ┌──────────────┐
              │  Database │          │  File Storage │
              │(riwayat,  │          │(logo, gambar, │
              │ favorit)  │          │ PDF, dll)     │
              └──────────┘          └──────────────┘
```

## 5. API Endpoint Contoh

```
POST   /api/qr/generate          # Generate QR code
GET    /api/qr/history           # Riwayat QR
PUT    /api/qr/:id/favorite      # Tandai favorit
DELETE /api/qr/:id               # Hapus riwayat
GET    /api/qr/:id/download      # Download ulang
POST   /api/qr/:id/share         # Bagikan
```

Parameter generate:
- `type` — website, text, wifi, whatsapp, email, phone, sms, vcard, location, event
- `content` — data tergantung tipe
- `format` — png, svg, pdf
- `size` — ukuran piksel
- `fgColor` — warna foreground
- `bgColor` — warna background
- `logo` — file logo (upload)
- `errorCorrection` — low, medium, quartile, high
