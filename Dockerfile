# Stage 1: Builder
FROM golang:1.24-alpine AS builder

WORKDIR /app

# Cài đặt dependencies
COPY go.mod go.sum* ./
RUN go mod download

# Sao chép mã nguồn
COPY . .

# Biên dịch ứng dụng
RUN CGO_ENABLED=0 GOOS=linux go build -o server ./cmd/server

# Stage 2: Runner
FROM alpine:3.20

WORKDIR /app

# Cài đặt chứng chỉ SSL và timezone
RUN apk --no-cache add ca-certificates tzdata

# Sao chép binary
COPY --from=builder /app/server .

# Chạy ứng dụng
EXPOSE 8001
CMD ["./server"]
