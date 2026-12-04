package main

import (
	"crypto/rand"
	"fmt"
	"html/template"
	"math/big"
	"net/http"
	"os"
	"strconv"
)

var sessions = make(map[string]int)

const htmlForm = `
<!DOCTYPE html>
<html lang="id">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>🎲 Game Tebak Angka</title>
    <link rel="stylesheet" href="/static/style.css">
</head>
<body>
<div class="game-container">
    <div class="card">
        <h1>
            <span>🎯</span> Tebak Angka
        </h1>
        <div class="subtitle">
            Aku menyembunyikan angka antara 1–100. Coba tebak!
        </div>

        {{if .Message}}
        <div class="message {{.MsgClass}}">
            <span class="emoji-icon">
                {{if eq .MsgClass "success"}}🎉
                {{else if eq .MsgClass "error"}}⚠️
                {{else}}💡
                {{end}}
            </span>
            <span>{{.Message}}</span>
        </div>
        {{end}}

        {{if not .GameOver}}
        <form method="POST">
            <div class="input-group">
                <label>📝 Masukkan tebakanmu</label>
                <input type="number" name="guess" min="1" max="100" placeholder="misal: 42" required autofocus>
            </div>
            <button type="submit">🔍 Tebak!</button>
        </form>
        <div class="footer">
            <div class="session-info">🆔 Sesi: {{.SessionID}}</div>
            <a href="/reset" style="text-decoration: none;">
                <button type="button" class="reset-btn" style="padding: 8px 16px; margin:0;">🔄 Reset Game</button>
            </a>
        </div>
        {{else}}
        <div style="text-align: center; margin: 20px 0;">
            <a href="/reset" style="text-decoration: none;">
                <button class="reset-btn" style="width: auto; padding: 12px 28px;">🎮 Main Lagi</button>
            </a>
        </div>
        {{end}}
        <hr>
        <p style="font-size: 0.7rem; text-align: center; color: #666;">✨ Setiap sesi punya angka rahasia sendiri ✨</p>
        
        <div class="credit">
            🎮 Game dibuat oleh developer <strong>Fikri Andarlan</strong>
        </div>
    </div>
</div>
</body>
</html>
`

type PageData struct {
	Message   string
	MsgClass  string
	GameOver  bool
	SessionID string
}

func main() {
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	http.HandleFunc("/", gameHandler)
	http.HandleFunc("/reset", resetHandler)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080" // default untuk local testing
	}

	fmt.Printf("🚀 Server berjalan di http://localhost:%s\n", port)
	fmt.Println("Tekan Ctrl+C untuk berhenti")
	http.ListenAndServe(":"+port, nil)
}

func gameHandler(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_id")
	if err != nil {
		sessionID := generateSessionID()
		cookie = &http.Cookie{
			Name:  "session_id",
			Value: sessionID,
			Path:  "/",
		}
		http.SetCookie(w, cookie)
	}

	sessionID := cookie.Value

	if _, exists := sessions[sessionID]; !exists {
		n, _ := rand.Int(rand.Reader, big.NewInt(100))
		secret := int(n.Int64()) + 1
		sessions[sessionID] = secret
	}

	message := ""
	msgClass := "info"
	gameOver := false

	if r.Method == http.MethodPost {
		guessStr := r.FormValue("guess")
		guess, err := strconv.Atoi(guessStr)

		if err != nil {
			message = "Masukkan angka yang valid!"
			msgClass = "error"
		} else {
			secret := sessions[sessionID]
			switch {
			case guess < 1 || guess > 100:
				message = "Tebakan harus antara 1 dan 100!"
				msgClass = "error"
			case guess == secret:
				message = fmt.Sprintf("Selamat! Angka %d adalah tebakan yang benar! 🎉", secret)
				msgClass = "success"
				gameOver = true
				delete(sessions, sessionID)
			case guess < secret:
				message = fmt.Sprintf("📈 Terlalu kecil! %d < angka rahasia", guess)
				msgClass = "info"
			case guess > secret:
				message = fmt.Sprintf("📉 Terlalu besar! %d > angka rahasia", guess)
				msgClass = "info"
			}
		}
	}

	shortID := sessionID
	if len(shortID) > 6 {
		shortID = shortID[len(shortID)-6:]
	}

	data := PageData{
		Message:   message,
		MsgClass:  msgClass,
		GameOver:  gameOver,
		SessionID: shortID,
	}

	tmpl := template.Must(template.New("game").Parse(htmlForm))
	tmpl.Execute(w, data)
}

func resetHandler(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_id")
	if err == nil {
		delete(sessions, cookie.Value)
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func generateSessionID() string {
	const chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, 16)
	for i := range b {
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(chars))))
		b[i] = chars[n.Int64()]
	}
	return string(b)
}
