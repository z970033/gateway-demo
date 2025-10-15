# Gateway-Demo

step1 透過prpto/demo.proto產生pd/demo.pd
```
protoc -I. -I/usr/local/include \
  --descriptor_set_out=pd/demo.pb \
  --include_imports \
  proto/demo.proto
```

step2 啟動監聽gateway (須先啟用grpc)
```
go run gateway/gateway.go
```

step3 grpc和gateway 都啟用，curl來呼叫api
```
curl -i "http://127.0.0.1:8888/getdemodetail?tid=\4"
```