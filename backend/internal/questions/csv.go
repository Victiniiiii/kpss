package questions

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"
)

// LoadDistribution, sorudagilimi.csv dosyasını okur.
// Format (tab ayraçlı): Ders, Konu, Soru Adedi
func LoadDistribution(path string) ([]Distribution, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	r := csv.NewReader(f)
	r.Comma = '\t'
	r.FieldsPerRecord = 3

	header, err := r.Read()
	if err != nil {
		return nil, fmt.Errorf("başlık okunamadı: %w", err)
	}
	_ = header

	var out []Distribution
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}

		adet, err := strconv.Atoi(rec[2])
		if err != nil {
			return nil, fmt.Errorf("soru adedi geçersiz (%s): %w", rec[2], err)
		}
		out = append(out, Distribution{
			Ders: rec[0],
			Konu: rec[1],
			Adet: adet,
		})
	}
	return out, nil
}
