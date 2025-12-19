# Go Web Scraper & Screenshot Tool

Bu proje, Go dili ve `chromedp` kütüphanesi kullanılarak geliştirilmiş basit ve etkili bir web kazıma (scraping) aracıdır. Belirtilen bir web sitesini ziyaret eder ve siteyle ilgili verileri yerel diskinize kaydeder.

## 🚀 Özellikler

*   **HTML Kaydı:** Sitenin kaynak kodlarını `.html` formatında kaydeder.
*   **Tam Sayfa Ekran Görüntüsü:** Sitenin boyutu ne olursa olsun, tam sayfa ekran görüntüsünü (full page screenshot) `.png` olarak alır.
*   **Link Çıkarma:** Sayfadaki tüm bağlantıları (`<a>` etiketleri) bulur ve bir `.txt` dosyasına listeler.
*   **Otomatik Klasörleme:** Çıktıları `sonuclar` klasörü altında, site adı ve tarih/saat etiketiyle düzenli bir şekilde saklar.

## 🛠️ Kurulum

Projeyi bilgisayarınıza indirdikten sonra gerekli bağımlılıkları yüklemek için terminalde şu komutu çalıştırın:

```bash
go mod tidy
```

## 💻 Kullanım

Programı çalıştırmak için terminale `go run main.go` komutunu ve ardından hedef web sitesinin adresini yazın.

**Örnek:**
```bash
go run main.go google.com
```
veya
```bash
go run main.go https://www.github.com
```

## 📂 Çıktılar

İşlem tamamlandığında `sonuclar` klasörü içinde şunları bulacaksınız:
1.  `[site]_data_[tarih].html` -> Kaynak kodları
2.  `[site]_screenshot_[tarih].png` -> Ekran görüntüsü
3.  `[site]_links_[tarih].txt` -> Link listesi

## 📝 Lisans

Bu proje açık kaynaklıdır ve eğitim amaçlı geliştirilmiştir.