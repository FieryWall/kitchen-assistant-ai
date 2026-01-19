package utils

import (
	"fmt"
	"net/http"
	"net/http/httputil"
	// ... інші імпорти
)

// LoggingRoundTripper перехоплює HTTP-запит та відповідь для логування
type LoggingRoundTripper struct {
	Next http.RoundTripper // Наступний транспорт у ланцюжку (зазвичай http.DefaultTransport)
}

// RoundTrip реалізує логіку перехоплення
func (lrt *LoggingRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	// --- ЛОГУВАННЯ ЗАПИТУ ---
	// Другий аргумент 'true' означає включення тіла запиту (JSON-payload)
	dump, err := httputil.DumpRequestOut(req, true)
	if err == nil {
		fmt.Printf("\n--- [OPENAI RAW REQUEST] ---\n%s\n", dump)
	} else {
		fmt.Printf("Помилка логування запиту: %v\n", err)
	}

	// Виконання запиту
	resp, err := lrt.Next.RoundTrip(req)

	// --- ЛОГУВАННЯ ВІДПОВІДІ ---
	if resp != nil {
		// Другий аргумент 'true' означає включення тіла відповіді
		respDump, respErr := httputil.DumpResponse(resp, true)
		if respErr == nil {
			fmt.Printf("\n--- [OPENAI RAW RESPONSE] ---\n%s\n", respDump)
		} else {
			fmt.Printf("Помилка логування відповіді: %v\n", respErr)
		}
	}
	return resp, err
}
