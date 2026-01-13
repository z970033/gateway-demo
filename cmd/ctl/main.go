package main

import (
	"context"
	"flag"
	"fmt"
	"gateway-demo/middleware"
	"gateway-demo/pkg/cmdx"
	"gateway-demo/pkg/env"
	"net/http"
	"strings"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/gateway"
	"github.com/zeromicro/go-zero/rest/httpx"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/status"
)

func main() {
	// 初始化環境
	env.Init()

	// 自動依環境拼 config 路徑
	defaultConfig := fmt.Sprintf("etc/%s/%s.yaml", env.Get(), cmdx.GetSource())

	// 仍允許 -f 覆蓋
	configFile := flag.String("f", defaultConfig, "config file")

	flag.Parse()

	var c gateway.GatewayConf
	conf.MustLoad(*configFile, &c, conf.UseEnv())

	// 先攔截是否有rpc錯誤
	httpx.SetErrorHandlerCtx(func(_ context.Context, err error) (int, any) {
		// 抓不到rpc的error code/msg，使用此預設
		rpcErrCode := "---錯誤代碼 Gateway 01---"
		rpcErrMsg := err.Error()

		// ★ 若是 gRPC status，解析出 gRPC code 與 details
		if st, ok := status.FromError(err); ok {
			// 取rpc回傳的 error msg
			rpcErrMsg = st.Message()

			// 取rpc回傳的 error code
			for _, d := range st.Details() {
				if ei, ok := d.(*errdetails.ErrorInfo); ok && ei.Reason != "" {
					rpcErrCode = ei.Reason
					break
				}
			}
		}

		// ★ 最後統一輸出 500 和 JSON 給 wrapResponse 處理
		return 500, middleware.APIReturn{
			Status:  "N",              // HTTP 層只要進到這裡就是錯誤
			Code:    rpcErrCode,       // 來自 ErrorInfo.Reason 或 fallback
			Message: rpcErrMsg,        // gRPC message 或 err.Error()
			Data:    map[string]any{}, // 預留給前端一致結構
		}
	})

	gw := gateway.MustNewServer(
		c,
		gateway.WithHeaderProcessor(headerProcessor),
	)

	defer gw.Stop()

	// log 紀錄
	gw.Use(middleware.LoggingMiddleware)

	// 註冊 middleware (有 HTTP 請求進來 → 進入 wrapResponse(w, r))
	// 最後統一包裝回傳 {status:"...", code:"...", message:"...", data: ...}
	gw.Use(middleware.WrapResponse)

	fmt.Printf("Starting gateway server at %s:%d (go-zero %s)...\n", c.Host, c.Port, cmdx.GetGoZeroVersion())

	gw.Start()
}

// headerProcessor 將 HTTP Header 轉換成 gRPC metadata 的 key:value 形式。
func headerProcessor(header http.Header) []string {
	var mdPairs []string

	// 傳送 gateway 端口
	headerSoure := fmt.Sprintf("x-gw-soure:%s", cmdx.GetSource())

	mdPairs = append(
		mdPairs,
		"x-from:gateway",
		headerSoure,
	)

	// 搬 HTTP header
	for k, vals := range header {
		if strings.HasPrefix(k, "Grpc-Metadata-") {
			continue
		}

		if len(vals) > 0 {
			// key 小寫 + 前綴，value 原樣
			safeKey := "x-gw-" + strings.ToLower(strings.ReplaceAll(k, " ", "-"))
			mdPairs = append(mdPairs, fmt.Sprintf("%s:%s", safeKey, vals[0]))
		}
	}

	return mdPairs
}
