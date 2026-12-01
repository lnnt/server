
package main

import (
	"context"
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

var client = &http.Client{
	Timeout: 0,
}

func main() {
	mux := http.NewServeMux()

	// 首页：展示下载页面
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}

		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Strict-Transport-Security", "max-age=31536000")

		if r.Method == http.MethodHead {
			return
		}

		fmt.Fprint(w, `<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <title>文件下载</title>
    <style>
        body {
            margin: 0;
            min-height: 100vh;
            display: flex;
            align-items: center;
            justify-content: center;
            background: #f5f7fa;
            font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;
        }
        .card {
            width: 320px;
            padding: 36px 24px;
            text-align: center;
            background: white;
            border-radius: 12px;
            box-shadow: 0 4px 20px rgba(0,0,0,.06);
        }
        h2 { color: #222; }
        p { color: #888; font-size: 14px; }
        a {
            display: block;
            margin-top: 28px;
            padding: 13px;
            color: white;
            background: #2563eb;
            border-radius: 8px;
            text-decoration: none;
        }
        a:hover { background: #1d4ed8; }
    </style>
</head>
<body>
    <div class="card">
        <h2>文件下载</h2>
        <p>xntimer.zip</p>
        <a href="/download">立即下载</a>
    </div>
</body>
</html>`)
	})

	// 下载接口：流式代理上游文件
	mux.HandleFunc("/download", downloadHandler)

	server := &http.Server{
		Addr:              listenAddr,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}

	log.Printf("Server listening on %s", listenAddr)
	log.Fatal(server.ListenAndServe())
}

func downloadHandler(w http.ResponseWriter, r *http.Request) {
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
		if r.Context().Err() != nil {
			return
		}
		log.Printf("Download failed: %v", err)
		http.Error(w, "Download failed", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Printf("Remote server returned %d", resp.StatusCode)
		http.Error(w, "Remote server error", http.StatusBadGateway)
		return
	}

	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition",
		`attachment; filename="`+fileName+`"`)
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Strict-Transport-Security", "max-age=31536000")

	if resp.ContentLength >= 0 {
		w.Header().Set("Content-Length", fmt.Sprintf("%d", resp.ContentLength))
	}

	if r.Method == http.MethodHead {
		return
	}

	if _, err := io.Copy(w, resp.Body); err != nil {
		log.Printf("Download stream interrupted: %v", err)
	}
}

// 保留 context 包，便于后续扩展下载取消等功能
var _ context.Context
