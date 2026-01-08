# =====================================================
# Build Stage
# =====================================================
ARG CMD_FOLDER

FROM golang:1.25-alpine AS builder

LABEL stage=gobuilder

ENV CGO_ENABLED=0

RUN apk update --no-cache && apk add --no-cache tzdata

WORKDIR /build

# 直接 COPY 全部，vendor 也會一起進來
COPY . .

# 建置時使用 vendor
RUN go build -mod=vendor -ldflags="-s -w" -o /app/main \
    cmd/${CMD_FOLDER}/main.go

# =====================================================
# Runtime Stage
# =====================================================
FROM golang:1.25-alpine

# 複製時區 / SSL 憑證
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=builder /usr/share/zoneinfo/Asia/Shanghai /usr/share/zoneinfo/Asia/Shanghai
ENV TZ=Asia/Shanghai

WORKDIR /app

COPY --from=builder /app/main /app/main
COPY /etc /app/etc
COPY --from=builder /build/pb /app/pb

EXPOSE 8080

CMD ["./main"]
