package questions

import (
	"math"
	"strings"
	"unicode"
)

type Source string

const (
	SourceCikmis    Source = "cikmis"
	SourceGenerated Source = "generated"
)

// Question, JSON dosyalarındaki birebir şemadır (id, soru, a-e, dogrucevap).
// Ders/Konu/Kaynak dosya yolundan türetilir; JSON'da saklanmaz.
type Question struct {
	ID         string `json:"id"`
	Soru       string `json:"soru"`
	A          string `json:"a"`
	B          string `json:"b"`
	C          string `json:"c"`
	D          string `json:"d"`
	E          string `json:"e"`
	DogruCevap string `json:"dogrucevap"`

	Ders   string `json:"ders"`
	Konu   string `json:"konu"`
	Kaynak Source `json:"kaynak"`
}

// Topic, bir ders/konu kombinasyonunun soru sayısı özetidir.
type Topic struct {
	Ders           string `json:"ders"`
	Konu           string `json:"konu"`
	CikmisCount    int    `json:"cikmis"`
	GeneratedCount int    `json:"generated"`
}

// Distribution, sorudagilimi.csv satırlarıdır.
type Distribution struct {
	Ders string `json:"ders"`
	Konu string `json:"konu"`
	Adet int    `json:"adet"`
}

var dersDisplay = map[string]string{
	"turkce":          "Türkçe",
	"matematik":       "Matematik",
	"tarih":           "Tarih",
	"cografya":        "Coğrafya",
	"vatandaslik":     "Vatandaşlık",
	"guncel_bilgiler": "Güncel Bilgiler",
}

func DersDisplayName(slug string) string {
	if v, ok := dersDisplay[slug]; ok {
		return v
	}
	return slug
}

// ComputeNet, ÖSYM kuralı: net = doğru − yanlış/4 (2 hane).
func ComputeNet(correct, wrong int) float64 {
	net := float64(correct) - float64(wrong)/4
	return math.Round(net*100) / 100
}

// Slugify, CSV'deki Türkçe görünen adları dosya/slug biçimine çevirir.
// Örnek: "Kurtuluş Savaşı" -> "kurtulus_savasi", "Türkçe" -> "turkce".
func Slugify(s string) string {
	replacer := strings.NewReplacer(
		"ç", "c", "ğ", "g", "ı", "i", "ö", "o", "ş", "s", "ü", "u",
		"Ç", "c", "Ğ", "g", "İ", "i", "I", "i", "Ö", "o", "Ş", "s", "Ü", "u",
	)
	s = replacer.Replace(s)
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == ' ' || r == '-':
			b.WriteByte('_')
		case r == '_':
			b.WriteByte('_')
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(unicode.ToLower(r))
		default:
			// nokta, virgül vb. atlanır
		}
	}
	return b.String()
}
