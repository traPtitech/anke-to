.PHONY: init
init:
	go mod download
	go install go.uber.org/mock/mockgen
	go install github.com/google/wire/cmd/wire

# docs/swagger/swagger.yaml から、サーバーとクライアントの生成コードをまとめて更新する
.PHONY: generate generate-server generate-client
generate: generate-server generate-client

generate-server:
	go generate ./openapi
	go generate -run "wire" ./...

generate-client:
	pnpm --dir client install --frozen-lockfile
	pnpm --dir client openapi:anke-to

.PHONY: dev
dev:
	docker-compose -f docker/dev/docker-compose.yaml up --build

.PHONY: test
test:
	-docker-compose -f docker/test/docker-compose.yaml down
	docker-compose -f docker/test/docker-compose.yaml up --build

.PHONY: build
build:
	go build -o anke-to