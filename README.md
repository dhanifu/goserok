# Disclaimer

```text
🚫 STOP & READ THIS FIRST 🛑

This tool is created for EDUCATIONAL purposes ONLY.
I am not responsible for any misuse of this tool.
Do not use this tool to scrape websites that prohibit scraping in their Terms of Service.
Always respect robots.txt and the website's policies.
```

# 🌊 GoSerok

**GoSerok** adalah alat *web scraping* berkinerja tinggi yang dibangun dengan bahasa Go. Proyek ini dirancang untuk mendemonstrasikan efisiensi *concurrency* di Go<!--, penggunaan *unit testing*, serta otomatisasi CI/CD-->.

<!-- ![Go Test Status](https://github.com/dhanifu/goserok/actions/workflows/go-test.yml/badge.svg) -->
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Go Version](https://img.shields.io/badge/Go-1.25+-00ADD8?style=flat&logo=go)](https://go.dev/)

## ✨ Fitur Unggulan

* **Fast & Concurrent**: Menggunakan *goroutines* untuk mengambil data dari banyak halaman sekaligus secara asinkron.
<!-- * **Polite Scraping**: Dilengkapi dengan *Rate Limiting* dan *Parallelism control* agar tidak membebani server target. -->
<!-- * **Testable Code**: Logika ekstraksi data dipisahkan dari mesin scraper sehingga dapat diuji secara independen. -->
<!-- * **CI/CD Ready**: Terintegrasi dengan GitHub Actions untuk pengujian otomatis setiap kali ada perubahan kode. -->

## 🛠️ Teknologi yang Digunakan

* **Language**: Go 1.25
* **Libraries**: 
    * [Colly](https://github.com/gocolly/colly) (Scraping Framework)
    * [Chromedp](https://github.com/chromedp/chromedp) (Headless Chrome/Chromium-based browser automation library for Go)
    * [Goquery](https://github.com/PuerkitoBio/goquery) (HTML Parsing)
<!-- * **Tools**: GitHub Actions, Unit Testing. -->

## 🚀 Cara Menjalankan

1.  **Clone Repositori**
    ```bash
    git clone [https://github.com/dhanifu/goserok.git](https://github.com/dhanifu/goserok.git)
    cd goserok
    ```

2.  **Install Dependensi**
    ```bash
    go mod tidy
    ```

3.  **Jalankan Scraper**
    ```bash
    go run main.go
    ```

<!-- ## 🧪 Pengujian

Untuk memastikan logika parser tetap berjalan dengan baik, jalankan perintah berikut:
```bash
go test ./... -v
```

## 🎯 Alur Kerja CI/CD

Repositori ini menggunakan GitHub Actions untuk menjaga kualitas kode. Setiap kali ada *push* atau *pull request* ke branch `main`, sistem akan otomatis:

1.  **Setup Go**: Mengatur lingkungan dengan versi Go yang sesuai (`1.25+`).
2.  **Test Execution**: Menjalankan semua *unit test* yang ada.
3.  **Coverage Report**: Menghitung dan menampilkan laporan cakupan kode (`coverage.out`). -->

## 📜 Lisensi

Proyek ini dilisensikan di bawah Lisensi MIT.