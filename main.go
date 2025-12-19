package main

import (
	"context"
	"fmt"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
)

func main() {
	// bu kısım full url kontrolü dosya isimleri klasör yoksa oluşturma işlemleri olduğu yer
	// fazla uzun sürerse işlemi iptal etme
	if len(os.Args) < 2 {
		fmt.Println("Hata: URL girmeyi unuttunuz.")
		fmt.Println("Kullanım: go run main.go google.com")
		return
	}

	rawURL := os.Args[1]
	if !strings.HasPrefix(rawURL, "http") {
		rawURL = "https://" + rawURL
	}

	parsedURL, _ := url.Parse(rawURL)
	host := parsedURL.Hostname()
	siteName := strings.TrimPrefix(host, "www.")
	siteName = strings.Split(siteName, ".")[0]

	outputDir := "sonuclar"
	timestamp := time.Now().Format("2006-01-02_15-04-05")

	dosyaEkrangörüntüsü := filepath.Join(outputDir, fmt.Sprintf("%s_screenshot_%s.png", siteName, timestamp))
	dosyaHTML := filepath.Join(outputDir, fmt.Sprintf("%s_data_%s.html", siteName, timestamp))
	dosyaLinkler := filepath.Join(outputDir, fmt.Sprintf("%s_links_%s.txt", siteName, timestamp))

	if _, err := os.Stat(outputDir); os.IsNotExist(err) {
		os.Mkdir(outputDir, 0755)
	}

	fmt.Printf("Hedef: %s\nKlasör kontrol edildi, islem basliyor\n", rawURL)

	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.WindowSize(1920, 1080),
	)

	allocCtx, cancel := chromedp.NewExecAllocator(context.Background(), opts...)
	defer cancel()

	ctx, cancel := chromedp.NewContext(allocCtx)
	defer cancel()

	ctx, cancel = context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	// veri çekme ekran görüntüsü html alma  dosyaya kaydetme falan filanın olduğu yer

	var htmlkodlari string
	var ekranGörüntüleri []byte
	var Linkler []string

	err := chromedp.Run(ctx,
		chromedp.Navigate(rawURL),
		chromedp.WaitVisible("body", chromedp.ByQuery),
		chromedp.OuterHTML("html", &htmlkodlari, chromedp.ByQuery),
		chromedp.FullScreenshot(&ekranGörüntüleri, 90),
		chromedp.Evaluate(`Array.from(document.querySelectorAll('a')).map(a => a.href)`, &Linkler),
	)

	if err != nil {
		log.Fatalf("HATA: Siteye bağlanılmadı. Detay: %v", err)
	}

	if err := os.WriteFile(dosyaHTML, []byte(htmlkodlari), 0644); err != nil {
		log.Fatal(err)
	}

	if err := os.WriteFile(dosyaEkrangörüntüsü, ekranGörüntüleri, 0644); err != nil {
		log.Fatal(err)
	}

	linksData := strings.Join(Linkler, "\n")
	if err := os.WriteFile(dosyaLinkler, []byte(linksData), 0644); err != nil {
		log.Fatal(err)
	}

	fmt.Println("------------------------------------------------")
	fmt.Println("İŞLEM BAŞARILI!")
	fmt.Printf("HTML Dosyası: %s\n", dosyaHTML)
	fmt.Printf("Ekran Görüntüsü: %s\n", dosyaEkrangörüntüsü)
	fmt.Printf("Linkler Dosyası: %s\n", dosyaLinkler)
	fmt.Println("------------------------------------------------")
}

// go run main.go link
