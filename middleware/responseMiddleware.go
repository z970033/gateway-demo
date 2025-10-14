package middleware

import (
	"bytes"
	"encoding/json"
	"net/http"
)

// APIReturn 回傳JSON格式
type APIReturn struct {
	Status  string      `json:"status"`
	Code    string      `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

// ResponseWriter 包裝器
type captureRW struct {
	http.ResponseWriter
	status int
	buf    bytes.Buffer
}

func (w *captureRW) WriteHeader(code int) { w.status = code }
func (w *captureRW) Write(p []byte) (int, error) {
	// 緩存成功回應 body
	//nolint:wrapcheck // bytes.Buffer.Write never returns an error
	return w.buf.Write(p) // 先緩存任何 http.Handler/HandlerFunc
}

// WrapResponse 統一包裝回應格式為 {status:"Y|N", code:"", message:"", data: ...}。
func WrapResponse(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 建立攔截器 writer (先預設200)
		crw := &captureRW{ResponseWriter: w, status: http.StatusOK}

		// 執行真正的路由/handler -> 寫到Write()buf
		// r Type: *http.Request,
		// r Value: &{GET /getexample HTTP/1.1 1 1 map[Accept:[*/*] User-Agent:[curl/8.7.1]] {0xc0005c72f0} <nil> 0 [] false 127.0.0.1:8888 map[] map[] <nil> map[] 127.0.0.1:52258 /getexample <nil> <nil> <nil>  0xc000380930 <nil> [] map[]}
		next(crw, r)

		// 小工具：錯誤時的JSON
		writeFixedErr := func(code, msg string) {
			// 主體JSON
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			// w.Header().Set("X-GW-Branch", "force-error") // debug 標記
			// 200請求成功
			w.WriteHeader(http.StatusOK)
			// 再次包裝JSON
			//nolint:errcheck // intentionally ignore Encode error; safe for simple write
			_ = json.NewEncoder(w).Encode(APIReturn{
				Status:  "N",
				Code:    code,
				Message: msg,
				Data:    []any{},
			})
		}

		// ---------- 錯誤：SetErrorHandlerCtx 有攔截到RPC非200的錯誤 ----------
		if crw.status != http.StatusOK {
			// 解析wrapResponse回傳的JSON
			var m map[string]any

			code, msg := "---錯誤代碼 Gateway 02---", "" // 無法解析時，使用預設code/msg

			if json.Unmarshal(crw.buf.Bytes(), &m) == nil {
				// 取攔截到的error code/msg
				if s, ok := m["code"].(string); ok && s != "" {
					code = s
				}

				if s, ok := m["message"].(string); ok {
					msg = s
				}
			}

			writeFixedErr(code, msg)

			return
		}

		// ---------- 錯誤：RPC未回傳正確JSON ----------
		var body any
		if err := json.Unmarshal(crw.buf.Bytes(), &body); err != nil {
			writeFixedErr("---錯誤代碼 Gateway 03---", "無法解析json")
			return
		}

		// ---------- 成功：統一包成 {status:"Y", code:"", message:"", data: ...} ----------
		outData := body
		if m, ok := body.(map[string]any); ok {
			if inner, ok2 := m["data"]; ok2 {
				outData = inner
			}
		}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		// w.Header().Set("X-GW-Wrapped", "1")
		w.WriteHeader(http.StatusOK)
		// 再次包裝JSON
		//nolint:errcheck // intentionally ignore Encode error; safe for simple write
		_ = json.NewEncoder(w).Encode(APIReturn{
			Status:  "Y",
			Code:    "",
			Message: "",
			Data:    outData,
		})
	}
}
