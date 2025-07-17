FROM harbor.grandhoo.com/piod/golang:1.20-alpine AS builder
WORKDIR /app1
COPY go.mod go.sum ./
ENV GOPROXY=https://goproxy.cn
RUN go mod download
COPY . .
COPY templates ./templates
COPY SaveFile ./SaveFile
COPY log ./log
RUN go build -ldflags="-s -w" -o main .
FROM harbor.grandhoo.com/piod/alpine:3.19.0
WORKDIR /app1
COPY --from=builder /app1/main .
COPY --from=builder /app1/templates ./templates
COPY --from=builder /app1/SaveFile ./SaveFile
COPY --from=builder /app1/log ./log
EXPOSE 8080
CMD ["./main"]