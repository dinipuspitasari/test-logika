package main

import (
	"encoding/json"
	"net/http"
)

type RequestSoal2 struct {
	TotalBelanja int `json:"total_belanja"`
	Dibayar      int `json:"dibayar"`
}

type PecahanUang struct {
	Pecahan int `json:"pecahan"`
	Jumlah  int `json:"jumlah"`
}

type ResponseSoal2 struct {
	IsSesuai    bool          `json:"is_sesuai"`
	Pesan       string        `json:"pesan,omitempty"`
	Kembalian   int           `json:"kembalian,omitempty"`
	PecahanUang []PecahanUang `json:"pecahan_uang,omitempty"`
}

func soal2Handler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	var req RequestSoal2
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON input", http.StatusBadRequest)
		return
	}

	if req.Dibayar < req.TotalBelanja {
		res := ResponseSoal2{
			IsSesuai: false,
			Pesan:    "False, kurang bayar",
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(res)
		return
	}

	kembalianAsli := req.Dibayar - req.TotalBelanja
	// Dibulatkan ke bawah ke 100 terdekat
	kembalianBulet := (kembalianAsli / 100) * 100

	pecahans := []int{100000, 50000, 20000, 10000, 5000, 2000, 1000, 500, 200, 100}
	var pecahanHasil []PecahanUang

	sisaAwal := kembalianBulet
	for _, p := range pecahans {
		if sisaAwal >= p {
			jml := sisaAwal / p
			pecahanHasil = append(pecahanHasil, PecahanUang{
				Pecahan: p,
				Jumlah:  jml,
			})
			sisaAwal = sisaAwal % p
		}
	}

	res := ResponseSoal2{
		IsSesuai:    true,
		Kembalian:   kembalianBulet,
		PecahanUang: pecahanHasil,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}
