# syntax=docker/dockerfile:1.29.0@sha256:572cebbc2b15e6f84c077742952674889cb63cd5e9b80abdffcbe587b6f19183

# build backend
FROM golang:1.27.5-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS server-base
RUN --mount=type=cache,target=/var/cache/apk \
  apk add --update git

WORKDIR /github.com/traPtitech/anke-to

COPY go.mod go.sum ./
RUN go mod download

# 直接 import する外部パッケージの一覧。中身が同じなら、次のステージの COPY 以降はキャッシュに当たる
FROM server-base AS server-imports
COPY . .
RUN go list -deps -f '{{with .Module}}{{if .Main}}{{join $.Imports "\n"}}{{end}}{{end}}' . > /all \
  && { grep -v "^$(go list -m)/" /all | sort -u > /imports; }

# 依存のコンパイル結果をレイヤーに残す。キャッシュマウントは CI のランナー間で引き継がれない
FROM server-base AS server-build
COPY --from=server-imports /imports /imports
RUN xargs go build < /imports

COPY . .
RUN go build -o /anke-to -ldflags "-s -w"

# run
FROM alpine:3.25.1@sha256:deacde40308b959536d03736c06b3d40e090189155a25fe244ec5c606cf9dc2e
WORKDIR /app

RUN apk --update --no-cache add tzdata \
  && cp /usr/share/zoneinfo/Asia/Tokyo /etc/localtime \
  && apk del tzdata \
  && mkdir -p /usr/share/zoneinfo/Asia \
  && ln -s /etc/localtime /usr/share/zoneinfo/Asia/Tokyo
RUN apk --update --no-cache add ca-certificates \
  && update-ca-certificates \
  && rm -rf /usr/share/ca-certificates

COPY --from=server-build /anke-to ./
ENTRYPOINT ["./anke-to"]
