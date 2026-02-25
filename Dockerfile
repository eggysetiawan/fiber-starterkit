FROM new-nexus.bri.co.id/mcp/base/golang:1.22-alpine AS builder

WORKDIR /src

ARG HTTP_PROXY
ARG HTTPS_PROXY
ARG NO_PROXY

ENV http_proxy=${HTTP_PROXY} \
    https_proxy=${HTTPS_PROXY} \
    no_proxy=bitbucket.bri.co.id \
    GOPRIVATE=bitbucket.bri.co.id/mod \
    GOINSECURE=bitbucket.bri.co.id \
    GIT_SSL_NO_VERIFY=true \
    GOPROXY=https://proxy.golang.org,direct \
    GO111MODULE=on

RUN apk add --no-cache ca-certificates tzdata git

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ENV HTTP_PROXY ""
ENV HTTPS_PROXY ""

ARG GOOS=linux
ARG GOARCH=amd64

RUN CGO_ENABLED=0 GOOS=${GOOS} GOARCH=${GOARCH} \
    go build -trimpath -buildvcs=false -ldflags="-s -w" -o /out/fiber-starterkit ./main.go

FROM new-nexus.bri.co.id/mcp/base/alpine:3.20.7

ENV HTTP_PROXY http://172.18.104.221:1707
ENV HTTPS_PROXY http://172.18.104.221:1707
RUN apk add --no-cache ca-certificates tzdata wget && \
    addgroup -S wpe && \
    adduser -S -D -H -G wpe wpe

WORKDIR /app

COPY --from=builder --chown=wpe:wpe /out/fiber-starterkit /app/fiber-starterkit
COPY --from=builder --chown=wpe:wpe /src/params /app/params

RUN mkdir -p /app/storage/logs && chown -R wpe:wpe /app

ARG APP_ENV=production
ENV TZ=Asia/Jakarta

ENV HTTP_PROXY ""
ENV HTTPS_PROXY ""

EXPOSE 9001

USER wpe

ENTRYPOINT ["/app/fiber-starterkit"]