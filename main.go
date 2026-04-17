package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// 1. Struktur Data untuk Input (Request) dan Output (Response)
type RequestKurung struct {
	Text string `json:"text"`
}

type ResponseKurung struct {
	Input   string `json:"input"`
	IsValid bool   `json:"is_valid"`
}

// 2. Fungsi Logika Asli (Validasi Kurung)
func validasiKurung(s string) bool {
	if len(s) < 1 || len(s) > 4096 {
		return false
	}
	var stack []rune
	pasangan := map[rune]rune{'>': '<', '}': '{', ']': '['}

	for _, char := range s {
		if char == '<' || char == '{' || char == '[' {
			stack = append(stack, char)
		} else if char == '>' || char == '}' || char == ']' {
			if len(stack) == 0 {
				return false
			}
			top := stack[len(stack)-1]
			if top == pasangan[char] {
				stack = stack[:len(stack)-1]
			} else {
				return false
			}
		}
	}
	return len(stack) == 0
}

// 3. Handler HTTP untuk Endpoint API
func checkKurungHandler(w http.ResponseWriter, r *http.Request) {
	// Pastikan hanya menerima method POST
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	// Baca data JSON dari body request
	var req RequestKurung
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid JSON input", http.StatusBadRequest)
		return
	}

	// Jalankan logika
	hasil := validasiKurung(req.Text)

	// Siapkan format balikan (response)
	res := ResponseKurung{
		Input:   req.Text,
		IsValid: hasil,
	}

	// Ubah response menjadi JSON dan kirim ke client
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}

// 4. Fungsi Main untuk Menjalankan Server
func main() {
	// Daftarkan endpoint (URL)
	http.HandleFunc("/api/validasi-kurung", checkKurungHandler)
	http.HandleFunc("/api/soal1", soal1Handler)
	http.HandleFunc("/api/soal2", soal2Handler)
	http.HandleFunc("/api/soal4", soal4Handler)

	// Serve the UI
	http.Handle("/", http.FileServer(http.Dir(".")))

	fmt.Println("Server Golang berjalan di http://localhost:8080")
	
	// Jalankan server di port 8080
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Gagal menjalankan server:", err)
	}
}