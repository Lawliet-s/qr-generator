# Diagram QR Generator

## 1. Arsitektur Sistem

```mermaid
graph TB
    subgraph Browser
        UI[HTML CSS JS]
        Preview[QR Preview]
        History[Riwayat Panel]
    end

    subgraph Server
        Router[Router Engine]
        Handler[Generate Handler]
        SVG[SVG Generator]
        PNG[PNG Generator]
        PDF[PDF Generator]
        Logo[Logo Overlay]
        HistoryDB[(Riwayat In-Memory)]
        FileStore[(Uploads Folder)]
    end

    subgraph External
        User[User]
    end

    User -->|Buka Browser| UI
    UI -->|POST generate| Router
    UI -->|POST upload logo| Router
    UI -->|GET history| Router
    UI -->|PUT favorite| Router
    UI -->|DELETE history| Router

    Router --> Handler
    Handler --> PNG
    Handler --> SVG
    Handler --> PDF
    Handler --> Logo
    Handler --> HistoryDB

    PNG -->|Response| UI
    SVG -->|Response| UI
    PDF -->|Response| UI
    Logo --> FileStore

    UI -->|Download| User
```

## 2. Alur Generate QR Code

```mermaid
sequenceDiagram
    actor User
    participant UI as Frontend
    participant API as API
    participant Builder as Content Builder
    participant QR as QR Library
    participant Render as Image Renderer

    User->>UI: Pilih jenis QR
    User->>UI: Isi form dan kustomisasi
    User->>UI: Klik Generate

    UI->>API: POST api generate
    Note over API: type fgColor bgColor size ecLevel logoPath

    API->>Builder: buildQRContent
    Builder-->>API: String QR content

    alt type website
        Note over Builder: encode https url
    else type wifi
        Note over Builder: encode WIFI credentials
    else type vcard
        Note over Builder: encode BEGIN VCARD
    else type event
        Note over Builder: encode VCALENDAR
    else type location
        Note over Builder: encode geo lat lng
    else type email
        Note over Builder: encode mailto
    end

    API->>QR: New content ecLevel
    QR-->>API: QR Bitmap 2D array

    API->>Render: generateQRPNG
    Note over Render: Iterate bitmap apply colors overlay logo
    Render-->>API: PNG bytes

    API->>Render: generateQRSVG
    Note over Render: Convert bitmap to SVG rect elements
    Render-->>API: SVG string

    API-->>UI: id content qrData svgData
    UI-->>User: Tampilkan preview dan tombol aksi
```

## 3. Diagram Kelas (Data Model)

```mermaid
classDiagram
    class GenerateRequest {
        +string type
        +string content
        +int size
        +string fgColor
        +string bgColor
        +string ecLevel
        +string logoPath
        +string format
        +string label
        +string websiteUrl
        +string textContent
        +string wifiSsid
        +string wifiPassword
        +string wifiEncryption
        +string whatsappPhone
        +string emailTo
        +string emailSubject
        +string emailBody
        +string phoneNumber
        +string smsPhone
        +string smsMessage
        +string vcardName
        +string vcardOrg
        +string vcardPhone
        +string vcardEmail
        +string vcardUrl
        +string vcardAddress
        +string locationLat
        +string locationLng
        +string eventTitle
        +string eventStart
        +string eventEnd
        +string eventLocation
        +string eventDescription
        +string pdfUrl
        +string imageUrl
        +string videoUrl
    }

    class GenerateResponse {
        +string id
        +string content
        +string qrData
        +string svgData
        +string pdfData
    }

    class QRItem {
        +string id
        +string type
        +string content
        +string label
        +bool favorite
        +time.Time createdAt
    }

    GenerateRequest --> GenerateResponse : menghasilkan
    GenerateRequest --> QRItem : disimpan sebagai
```

## 4. Decision Tree — Jenis QR

```mermaid
flowchart TD
    Start[Mulai] --> SelectType{Pilih Jenis QR}

    SelectType -->|Website| F1[Input: URL]
    SelectType -->|Text| F2[Input: Teks bebas]
    SelectType -->|WiFi| F3[Input: SSID, Password, Enkripsi]
    SelectType -->|WhatsApp| F4[Input: Nomor Telepon]
    SelectType -->|Email| F5[Input: To, Subject, Body]
    SelectType -->|Phone| F6[Input: Nomor Telepon]
    SelectType -->|SMS| F7[Input: Nomor + Pesan]
    SelectType -->|vCard| F8[Input: Nama, Telepon, Email, dll]
    SelectType -->|Location| F9[Input: Latitude, Longitude]
    SelectType -->|Event| F10[Input: Judul, Waktu, Lokasi]
    SelectType -->|PDF| F11[Input: URL PDF]
    SelectType -->|Image| F12[Input: URL Gambar]
    SelectType -->|Video| F13[Input: URL Video]

    F1 --> Custom{Kustomisasi}
    F2 --> Custom
    F3 --> Custom
    F4 --> Custom
    F5 --> Custom
    F6 --> Custom
    F7 --> Custom
    F8 --> Custom
    F9 --> Custom
    F10 --> Custom
    F11 --> Custom
    F12 --> Custom
    F13 --> Custom

    Custom --> Color[Atur Warna QR & Background]
    Custom --> Size[Atur Ukuran]
    Custom --> ECC[Pilih Error Correction]
    Custom --> Logo[Upload Logo Tengah]

    Color --> Generate[Generate QR]
    Size --> Generate
    ECC --> Generate
    Logo --> Generate

    Generate --> Preview[Tampilkan Preview]
    Preview --> Action{Aksi}

    Action --> DownloadPNG[Download PNG]
    Action --> DownloadSVG[Download SVG]
    Action --> DownloadPDF[Download PDF]
    Action --> CopyLink[Salin Tautan]
    Action --> Share[Bagikan Langsung]
    Action --> SaveToHistory[Simpan ke Riwayat]
```

## 5. Format Data QR per Tipe

```mermaid
flowchart LR
    subgraph Website
        W["https://example.com"]
    end
    subgraph WiFi
        WF["WIFI:T:WPA;S:Guest;P:pass123;;"]
    end
    subgraph WhatsApp
        WA["https://wa.me/6281234567890"]
    end
    subgraph Email
        EM["mailto:a@b.com?subject=Hi&body=Hello"]
    end
    subgraph Phone
        PH["tel:+6281234567890"]
    end
    subgraph SMS
        SM["SMSTO:+62812:Halo"]
    end
    subgraph vCard
        VC["BEGIN:VCARD<br/>FN:John Doe<br/>TEL:+62812<br/>END:VCARD"]
    end
    subgraph Location
        LC["geo:-6.2088,106.8456"]
    end
    subgraph Event
        EV["BEGIN:VCALENDAR<br/>BEGIN:VEVENT<br/>SUMMARY:Rapat<br/>END:VEVENT<br/>END:VCALENDAR"]
    end

    QR[QR Code Matrix] --- Website
    QR --- WiFi
    QR --- WhatsApp
    QR --- Email
    QR --- Phone
    QR --- SMS
    QR --- vCard
    QR --- Location
    QR --- Event
```

## 6. Arsitektur Deployment

```mermaid
graph LR
    subgraph Dev
        EXE[qr-generator.exe]
        STATIC[static folder]
        TMPL[templates folder]
        UPL[uploads folder]
    end

    subgraph Runtime
        PORT[port 8080]
        GIN[Gin Engine]
        MEM[(History In-Memory)]
    end

    subgraph Client
        BROWS[Browser]
    end

    EXE --> GIN
    GIN --> STATIC
    GIN --> TMPL
    GIN --> UPL
    GIN --> MEM
    GIN --> PORT
    BROWS -->|HTTP| PORT

    note0[One binary deployment no database required]
```

## 7. User Flow (Cara Penggunaan)

```mermaid
flowchart TD
    Start(["Mulai"]) --> A[Buka http://localhost:8080]
    A --> B{Ingin buat QR?}
    
    B -->|Ya| C[Pilih jenis QR dari 13 opsi]
    B -->|Tidak| H[Lihat riwayat QR sebelumnya]
    
    C --> D[Isi form sesuai jenis]
    D --> E[Sesuaikan tampilan]
    
    subgraph E
        E1[Pilih warna QR]
        E2[Pilih warna background]
        E3[Atur ukuran]
        E4[Pilih error correction]
        E5[Upload logo]
    end
    
    E --> F{Preview sudah sesuai?}
    F -->|Belum| D
    F -->|Sudah| G[Download / Simpan]
    
    G --> G1{Pilih aksi}
    G1 -->|Download PNG| G1a[QR tersimpan sebagai .png]
    G1 -->|Download SVG| G1b[QR tersimpan sebagai .svg]
    G1 -->|Download PDF| G1c[QR tersimpan sebagai .pdf]
    G1 -->|Salin Link| G1d[Teks QR tercopy ke clipboard]
    G1 -->|Bagikan| G1e[Muncul dialog share OS]
    
    G1a --> I[QR otomatis tersimpan di riwayat]
    G1b --> I
    G1c --> I
    G1d --> I
    G1e --> I
    
    I --> J{Mau buat QR lain?}
    J -->|Ya| C
    J -->|Tidak| K[Selesai]
    
    H --> H1[Cari riwayat]
    H1 --> H2{Ada yang dicari?}
    H2 -->|Ya| H3[Klik item riwayat]
    H2 -->|Tidak| B
    H3 --> H4{Ingin apa?}
    H4 -->|Tandai favorit| H5[Klik bintang]
    H4 -->|Hapus| H6[Klik X]
    H4 -->|Download ulang| G1
    H5 --> B
    H6 --> B
```

### Penjelasan Langkah demi Langkah

| Langkah | Tindakan | Deskripsi |
|---------|----------|-----------|
| 1 | Buka browser | Ketik `http://localhost:8080` |
| 2 | Pilih jenis QR | Klik salah satu dari 13 tombol jenis (Website, Text, WiFi, dll) |
| 3 | Isi form | Masukkan data sesuai jenis yang dipilih (URL, SSID, nomor, dll) |
| 4 | Kustomisasi | Atur warna, ukuran, error correction, upload logo |
| 5 | Generate | Klik tombol **Generate QR Code** |
| 6 | Preview | Lihat hasil QR code di panel preview |
| 7 | Aksi | Download PNG/SVG/PDF, salin link, atau bagikan langsung |
| 8 | Riwayat | Semua QR otomatis tersimpan di panel riwayat samping |
| 9 | Favorit | Tandai QR favorit dengan klik bintang |
| 10 | Cari | Gunakan kolom search di riwayat untuk mencari QR lama |