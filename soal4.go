package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type RequestSoal4 struct {
	JumlahCutiBersama int    `json:"jumlah_cuti_bersama"`
	TanggalJoin       string `json:"tanggal_join"`
	TanggalRencana    string `json:"tanggal_rencana"`
	DurasiCuti        int    `json:"durasi_cuti"`
}

type ResponseSoal4 struct {
	BolehCuti bool   `json:"boleh_cuti"`
	Alasan    string `json:"alasan,omitempty"`
}

func soal4Handler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	var req RequestSoal4
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON input", http.StatusBadRequest)
		return
	}

	formatTanggal := "2006-01-02"
	joinDate, errJoin := time.Parse(formatTanggal, req.TanggalJoin)
	planDate, errPlan := time.Parse(formatTanggal, req.TanggalRencana)

	if errJoin != nil || errPlan != nil {
		http.Error(w, "Invalid date format, use YYYY-MM-DD", http.StatusBadRequest)
		return
	}

	if req.DurasiCuti > 3 {
		res := ResponseSoal4{
			BolehCuti: false,
			Alasan:    "Karena durasi cuti pribadi maksimal 3 hari berurutan",
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(res)
		return
	}

	aktifCutiDate := joinDate.AddDate(0, 0, 180)
	if planDate.Before(aktifCutiDate) {
		res := ResponseSoal4{
			BolehCuti: false,
			Alasan:    "Karena belum 180 hari sejak tanggal join karyawan",
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(res)
		return
	}

	cutiKantor := 14
	cutiPribadiFull := cutiKantor - req.JumlahCutiBersama

	akhirTahun := time.Date(joinDate.Year(), 12, 31, 0, 0, 0, 0, joinDate.Location())
	hariEfektif := int(akhirTahun.Sub(aktifCutiDate).Hours() / 24)
	if hariEfektif < 0 {
		hariEfektif = 0
	}

	if planDate.Year() == joinDate.Year() {
		kuotaTahunPertama := (hariEfektif * cutiPribadiFull) / 365

		if req.DurasiCuti > kuotaTahunPertama {
			res := ResponseSoal4{
				BolehCuti: false,
				Alasan:    fmt.Sprintf("Karena hanya boleh mengambil %d hari cuti", kuotaTahunPertama),
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(res)
			return
		}
	}

	res := ResponseSoal4{
		BolehCuti: true,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}
