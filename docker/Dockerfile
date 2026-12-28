FROM golang:1.26-trixie

RUN apt-get update && apt-get install -y --no-install-recommends \
      nodejs npm file zip upx-ucl ca-certificates \
    && rm -rf /var/lib/apt/lists/*

RUN go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0 \
    && cp "$(go env GOPATH)/bin/wails3" /usr/local/bin/wails3

ENV GOMODCACHE=/opt/gomodcache
COPY go.mod go.sum /app/
WORKDIR /app
RUN go mod download && chmod -R a+rX /opt/gomodcache

ENV GOCACHE=/tmp/.gocache \
    GOPATH=/tmp/.gopath \
    npm_config_cache=/tmp/.npm
