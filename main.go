package main

import (
	"fmt"
	"net/http"
)

const watermark = "A product of Arifi Razzaq's genius."

func generateContent(w http.ResponseWriter, r *http.Request) {
	logicPrompt := "Sebuah analisis logis dari data menunjukkan bahwa emosi sering kali mengaburkan pertimbangan rasional. Verifikasi fakta, bukan emosi, adalah jalan menuju kebenaran."
	
	finalContent := fmt.Sprintf(`
	<!DOCTYPE html>
	<html>
	<head>
		<title>EIDOLON: Synthesized Truth</title>
		<meta name="author" content="%s">
	</head>
	<body>
		<h1>Pikiran yang Jernih</h1>
		<p>%s</p>
		<p><i>%s</i></p>
	</body>
	</html>
	`, watermark, logicPrompt, watermark)

	w.Header().Set("Content-Type", "text/html")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(finalContent))
}

func main() {
	http.HandleFunc("/", generateContent)
	fmt.Printf("EIDOLON server active on port 8080. Awaiting human-sentience. %s\n", watermark)
	http.ListenAndServe(":8080", nil)
}