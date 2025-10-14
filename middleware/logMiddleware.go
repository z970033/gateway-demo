package middleware

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

// LoggingMiddleware 是一個 HTTP 中介層，用於記錄請求與回應資訊。
func LoggingMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// 讀取 request body
		var bodyBytes []byte

		if r.Body != nil {
			var err error

			bodyBytes, err = io.ReadAll(r.Body)
			if err != nil {
				logx.Errorf("failed to read request body: %v", err)
			}

			// 讀過之後要還原，否則 handler 會讀不到
			r.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
		}

		// 補上 method、path
		r.Header.Set("Grpc-Metadata-Method", r.Method)
		r.Header.Set("Grpc-Metadata-Path", r.URL.Path)

		next(w, r)

		// duration
		duration := time.Since(start)

		// 先清掉原本 Content-Type
		w.Header().Del("Content-Type")
		w.Header().Set("Content-Type", "application/json; charset=utf-8")

		// 收集 header（排除 Cookie）
		headerMap := map[string]string{}

		for k, v := range r.Header {
			if strings.EqualFold(k, "cookie") {
				continue
			}
			// 用逗號把 slice 轉成字串
			headerMap[k] = strings.Join(v, ",")
		}

		// 收集 cookie
		cookieMap := map[string]string{}
		for _, c := range r.Cookies() {
			cookieMap[c.Name] = c.Value
		}

		// 完整 URL，包括 host
		scheme := "http"
		if r.TLS != nil {
			scheme = "https"
		}

		fullURL := fmt.Sprintf("%s://%s%s", scheme, r.Host, r.RequestURI)

		// 機器名稱
		hostname, err := os.Hostname()
		if err != nil {
			logx.Errorf("failed to get hostname: %v", err)

			hostname = "unknown"
		}

		// 記錄到全域 log 欄位
		logx.AddGlobalFields(
			logx.Field("headers", headerMap),
			logx.Field("cookies", cookieMap),
			logx.Field("method", r.Method),
			logx.Field("host", r.Host),
			logx.Field("path", r.URL.Path),          // 路徑
			logx.Field("remote_addr", r.RemoteAddr), // client IP
			logx.Field("request_uri", fullURL),
			logx.Field("params", r.URL.Query()), // Query 參數
			logx.Field("pod_name", hostname),
			logx.Field("request_body", string(bodyBytes)),
			logx.Field("request_time(s)", duration.Seconds()),
			logx.Field("request_time(ms)", float64(duration.Microseconds())/1000),
		)
	}
}
