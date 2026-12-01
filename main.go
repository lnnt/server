
package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

const (
	sourceURL  = "https://tempfile.temputils.com/qS1wTC/xntimer.zip"
	fileName   = "xntimer.zip"
	listenAddr = ":10000"
)

func main() {
	client := &http.Client{
		Timeout: 0, // 不限制整个下载过程的总时长
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}

		req, err := http.NewRequestWithContext(
			r.Context(),
			r.Method,
			sourceURL,
			nil,
		)
		if err != nil {
			http.Error(w, "Create request failed", http.StatusInternalServerError)
			return
		}

		resp, err := client.Do(req)
		if err != nil {
			log.Printf("Download failed: %v", err)
			http.Error(w, "Download failed", http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			http.Error(w, fmt.Sprintf("Remote server returned %d", resp.StatusCode),
				http.StatusBadGateway)
			return
		}

w.Header().Set(
    "Strict-Transport-Security",
    "max-age=31536000",
)
		w.Header().Set("Content-Type", "application/zip")
		w.Header().Set("Content-Disposition", `attachment; filename="`+fileName+`"`)
		w.Header().Set("Cache-Control", "no-store")

		if resp.ContentLength >= 0 {
			w.Header().Set("Content-Length", fmt.Sprintf("%d", resp.ContentLength))
		}

		if r.Method == http.MethodHead {
			return
		}

		if _, err := io.Copy(w, resp.Body); err != nil {
			log.Printf("Stream download failed: %v", err)
		}
	})

	server := &http.Server{
		Addr:              listenAddr,
		ReadHeaderTimeout: 10 * time.Second,
	}

	log.Printf("Download server listening on %s", listenAddr)
	log.Fatal(server.ListenAndServe())
}
