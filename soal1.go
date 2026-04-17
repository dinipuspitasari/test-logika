package main

import (
	"encoding/json"
	"net/http"
)

type RequestSoal1 struct {
	Strings []string `json:"strings"`
}

type ResponseSoal1 struct {
	MatchFound bool  `json:"match_found"`
	Indices    []int `json:"indices,omitempty"`
}

// Fungsi manual untuk membandingkan string case insensitive sesuai arahan (tanpa fungsi built-in array/string lookup)
func isEqualIgnoreCase(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		charA := a[i]
		charB := b[i]
		if charA >= 'A' && charA <= 'Z' {
			charA += 32
		}
		if charB >= 'A' && charB <= 'Z' {
			charB += 32
		}
		if charA != charB {
			return false
		}
	}
	return true
}

func soal1Handler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	var req RequestSoal1
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON input", http.StatusBadRequest)
		return
	}

	var found bool
	var indices []int

	for i := 0; i < len(req.Strings); i++ {
		for j := i + 1; j < len(req.Strings); j++ {
			if isEqualIgnoreCase(req.Strings[i], req.Strings[j]) {
				found = true
				indices = []int{i + 1, j + 1}
				break
			}
		}
		if found {
			break
		}
	}

	res := ResponseSoal1{
		MatchFound: found,
		Indices:    indices,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}
