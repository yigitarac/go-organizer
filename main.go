package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type dosyalar struct {
	Uzanti   string
	Yol      string
	DosyaAdi string
}

func main() {
	if len(os.Args) == 2 {
		gonderilecekDosyalar := dosyaOku(os.Args[1])
		tamamlanmisDosyalar := klasorOlustur(os.Args[1], gonderilecekDosyalar)
		dosyalariKlasorlereTasi(os.Args[1], tamamlanmisDosyalar)
	} else {
		fmt.Println("Doğru kullanım -> organize <yol>")
	}
}
func dosyaOku(path string) (dondurulenDosyalar []dosyalar) {
	var listelenenDosyalar []dosyalar
	okunanDosya, err := os.ReadDir(path)
	if err != nil {
		fmt.Println("Dosya okunamadı")
		return
	}
	for _, dosya := range okunanDosya {
		var bosDosya dosyalar
		if !dosya.IsDir() {
			bosDosya.DosyaAdi = dosya.Name()
			bosDosya.Uzanti = filepath.Ext(dosya.Name())
			bosDosya.Yol = filepath.Join(path, bosDosya.DosyaAdi)
			listelenenDosyalar = append(listelenenDosyalar, bosDosya)
		}
	}
	return listelenenDosyalar
}
func klasorOlustur(mevcutKlasor string, alinanDosyalar []dosyalar) (bitenDosyalar []dosyalar) {
	for _, dosya := range alinanDosyalar {
		temizlenmisUzanti := strings.TrimPrefix(dosya.Uzanti, ".")
		olusturulacakDosyaninUzantisi := filepath.Join(mevcutKlasor, temizlenmisUzanti)
		os.MkdirAll(olusturulacakDosyaninUzantisi, 0755)
	}
	return alinanDosyalar
}
func dosyalariKlasorlereTasi(mevcutKlasor string, gelenDosyalar []dosyalar) {
	for _, dosya := range gelenDosyalar {
		klasorAdi := strings.TrimPrefix(dosya.Uzanti, ".")
		yol := filepath.Join(mevcutKlasor, klasorAdi, dosya.DosyaAdi)
		os.Rename(dosya.Yol, yol)
	}
}
