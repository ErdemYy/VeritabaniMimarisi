# Bitcask DB 🚀

![Bitcask DB Banner](https://img.shields.io/badge/Status-Active-emerald?style=for-the-badge) 
![Golang](https://img.shields.io/badge/Go-1.22+-00ADD8?style=for-the-badge&logo=go)
![Rust](https://img.shields.io/badge/Rust-Tauri-000000?style=for-the-badge&logo=rust)
![React](https://img.shields.io/badge/React-Vite-61DAFB?style=for-the-badge&logo=react)

*Read this document in / Bu dokümanı farklı bir dilde okuyun:*
- [English](#english)
- [Türkçe](#türkçe)

---

## English

### Overview
**Bitcask DB** is a custom, high-performance Key-Value database engine built entirely from scratch using Go (Golang). It utilizes the "Bitcask" (Log-Structured, Append-Only) architecture to guarantee ultra-fast writes and reads.

This repository doesn't just provide a database; it comes with a blazingly fast **gRPC Server** and a stunning, professional **Desktop Management Client** powered by **Tauri (Rust)**, **React (Vite)**, and **Tailwind CSS**. The UI aesthetic is heavily inspired by modern developer platforms like Supabase.

### 🌟 Key Features
- **Local Storage Engine:** Built completely from scratch using the Go standard library (`os`, `io`, `binary`).
- **Log-Structured (Append-Only):** Ensures high write throughput and sequential disk access.
- **Crash Recovery:** Automatically reconstructs the in-memory `KeyDir` index from disk upon startup.
- **gRPC Network Layer:** Uses Protobufs to handle external connections and live stream server telemetry (CPU, RAM, Total Keys).
- **Tauri Desktop Client:** Native Rust performance combined with a modern React UI. Features a Dashboard, Data Explorer/Table Editor, and Query Terminal.
- **GitHub Actions CI/CD:** Fully automated multi-platform application building and packaging.

### 🛠️ Getting Started
#### 1. Running the Database Server (Go)
```bash
go run main.go
# Starts the engine and gRPC server on 127.0.0.1:50051
```

#### 2. Running the Desktop UI (Tauri)
```bash
cd desktop-app
npm install
npm run tauri dev
```

---

## Türkçe

### Genel Bakış
**Bitcask DB**, tamamen sıfırdan Go (Golang) ile geliştirilmiş, yüksek performanslı, özel bir Anahtar-Değer (Key-Value) veritabanı motorudur. Çok yüksek hızda yazma ve okuma garantisi vermek için "Bitcask" (Log-Yapılı, Sadece-Eklemeli) mimarisini kullanır.

Bu depo sadece bir veritabanı içermez; aynı zamanda ışık hızında çalışan bir **gRPC Sunucusu** ve **Tauri (Rust)**, **React (Vite)**, **Tailwind CSS** kullanılarak tasarlanmış, Supabase esintili inanılmaz estetik ve modern bir **Masaüstü Yönetim İstemcisi** barındırır.

### 🌟 Temel Özellikler
- **Yerel Depolama Motoru:** Yalnızca Go standart kütüphaneleri (`os`, `io`, `binary`) kullanılarak sıfırdan inşa edildi.
- **Log-Yapılı Mimari (Append-Only):** Sıralı disk erişimi ile yüksek veri yazma kapasitesi sağlar.
- **Çökme Kurtarma (Crash Recovery):** Yeniden başlatıldığında diskteki verileri okuyarak bellekteki `KeyDir` indeksini otomatik olarak yeniden oluşturur.
- **gRPC Ağ Katmanı:** Dış bağlantıları sağlamak ve sunucu metriklerini (CPU, RAM) canlı yayınlamak (stream) için Protobuf kullanır.
- **Tauri Masaüstü İstemcisi:** Rust performansını modern bir React arayüzüyle birleştirir. Dashboard, Tablo Editörü ve Sorgu Terminali içerir.
- **GitHub Actions CI/CD:** Çoklu platformlar (Windows, Mac, Linux) için otomatik paketleme (Release) süreçleri hazır.

### 🛠️ Kurulum ve Başlatma
#### 1. Veritabanı Sunucusunu Başlatma (Go)
```bash
go run main.go
# Veritabanı motorunu ve gRPC sunucusunu 127.0.0.1:50051 portunda başlatır.
```

#### 2. Masaüstü Arayüzünü Başlatma (Tauri)
```bash
cd desktop-app
npm install
npm run tauri dev
```
