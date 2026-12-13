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

SPEC_VERIFY_STEPS ?= 5
QUINT ?= $(shell if [ -x spec/node_modules/.bin/quint ]; then echo spec/node_modules/.bin/quint; else echo npx --yes @informalsystems/quint@0.35.0; fi)

.PHONY: spec-check spec-verify spec-traces
spec-check:
	$(QUINT) typecheck spec/domain.qnt
	$(QUINT) typecheck spec/state_machine.qnt
	$(QUINT) test --main=domain spec/domain.qnt
	$(QUINT) test --main=state_machine spec/state_machine.qnt
	$(QUINT) run --main=state_machine --invariant=AllInvariants --max-samples=10000 --max-steps=25 spec/state_machine.qnt

spec-verify:
	$(QUINT) verify --main=state_machine --invariant=AllInvariants --max-steps=$(SPEC_VERIFY_STEPS) spec/state_machine.qnt

spec-traces:
	rm -f spec/traces/*.itf.json
	$(QUINT) run --main=state_machine --invariant=AllInvariants --seed=42 --max-samples=6 --n-traces=6 --max-steps=25 --out-itf='spec/traces/trace_{seq}.itf.json' spec/state_machine.qnt
	$(QUINT) run --main=state_machine --invariant=AllInvariants --seed=101 --max-samples=10000 --n-traces=1 --max-steps=25 --observation='lastEvent.operation == CreateResponse and lastEvent.decision == DuplicateResponse' --out-itf='spec/traces/obs_post409_{seq}.itf.json' spec/state_machine.qnt
	$(QUINT) run --main=state_machine --invariant=AllInvariants --seed=102 --max-samples=10000 --n-traces=1 --max-steps=25 --observation='lastEvent.operation == CreateResponse and lastEvent.decision == Forbidden' --out-itf='spec/traces/obs_post403_{seq}.itf.json' spec/state_machine.qnt
	$(QUINT) run --main=state_machine --invariant=AllInvariants --seed=103 --max-samples=10000 --n-traces=1 --max-steps=25 --observation='lastEvent.operation == EditResponse and lastEvent.decision == CannotRevertSubmittedToDraft' --out-itf='spec/traces/obs_editresp400_{seq}.itf.json' spec/state_machine.qnt
	$(QUINT) run --main=state_machine --invariant=AllInvariants --seed=104 --max-samples=10000 --n-traces=1 --max-steps=25 --observation='lastEvent.operation == EditResponse and lastEvent.decision == DisallowMutation' --out-itf='spec/traces/obs_editresp405_{seq}.itf.json' spec/state_machine.qnt
	$(QUINT) run --main=state_machine --invariant=AllInvariants --seed=105 --max-samples=10000 --n-traces=1 --max-steps=25 --observation='lastEvent.operation == DeleteResponse and lastEvent.decision == Allowed' --out-itf='spec/traces/obs_delresp200_{seq}.itf.json' spec/state_machine.qnt
	$(QUINT) run --main=state_machine --invariant=AllInvariants --seed=106 --max-samples=10000 --n-traces=1 --max-steps=25 --observation='lastEvent.operation == DeleteResponse and lastEvent.decision == DisallowMutation' --out-itf='spec/traces/obs_delresp405_{seq}.itf.json' spec/state_machine.qnt
	$(QUINT) run --main=state_machine --invariant=AllInvariants --seed=107 --max-samples=10000 --n-traces=1 --max-steps=25 --observation='lastEvent.operation == ReadResponse and lastEvent.decision == Forbidden' --out-itf='spec/traces/obs_readresp403_{seq}.itf.json' spec/state_machine.qnt
	$(QUINT) run --main=state_machine --invariant=AllInvariants --seed=108 --max-samples=10000 --n-traces=1 --max-steps=25 --observation='lastEvent.operation == ReadResponse and lastEvent.decision == Allowed' --out-itf='spec/traces/obs_readresp200_{seq}.itf.json' spec/state_machine.qnt
	$(QUINT) run --main=state_machine --invariant=AllInvariants --seed=109 --max-samples=10000 --n-traces=1 --max-steps=25 --observation='lastEvent.operation == EditQuestionnaire and lastEvent.decision == Allowed and lastEvent.notified' --out-itf='spec/traces/obs_republish_{seq}.itf.json' spec/state_machine.qnt
	$(QUINT) run --main=state_machine --invariant=AllInvariants --seed=110 --max-samples=10000 --n-traces=1 --max-steps=25 --observation='lastEvent.operation == SendReminder and lastEvent.notified' --out-itf='spec/traces/obs_reminder_{seq}.itf.json' spec/state_machine.qnt
	$(QUINT) run --main=state_machine --invariant=AllInvariants --seed=111 --max-samples=10000 --n-traces=1 --max-steps=25 --observation='lastEvent.operation == ReadQuestionnaire and lastEvent.decision == Forbidden' --out-itf='spec/traces/obs_readq403_{seq}.itf.json' spec/state_machine.qnt
	$(QUINT) run --main=state_machine --invariant=AllInvariants --seed=112 --max-samples=10000 --n-traces=1 --max-steps=25 --observation='lastEvent.operation == EditResponse and lastEvent.decision == Allowed' --out-itf='spec/traces/obs_editresp200_{seq}.itf.json' spec/state_machine.qnt
	$(QUINT) run --main=state_machine --invariant=AllInvariants --seed=113 --max-samples=10000 --n-traces=1 --max-steps=25 --observation='lastEvent.operation == EditResponse and lastEvent.decision == Forbidden' --out-itf='spec/traces/obs_editresp403_{seq}.itf.json' spec/state_machine.qnt
	$(QUINT) run --main=state_machine --invariant=AllInvariants --seed=114 --max-samples=10000 --n-traces=1 --max-steps=25 --observation='lastEvent.operation == DeleteResponse and lastEvent.decision == Forbidden' --out-itf='spec/traces/obs_delresp403_{seq}.itf.json' spec/state_machine.qnt
	$(QUINT) run --main=state_machine --invariant=AllInvariants --seed=115 --max-samples=10000 --n-traces=1 --max-steps=25 --observation='lastEvent.operation == SendReminder and lastEvent.notified and lastEvent.allMentionTarget' --out-itf='spec/traces/obs_all_mention_reminder_{seq}.itf.json' spec/state_machine.qnt
	$(QUINT) run --main=state_machine --invariant=AllInvariants --seed=116 --max-samples=10000 --n-traces=1 --max-steps=25 --observation='lastEvent.operation == CreateQuestionnaire and lastEvent.decision == InvalidAdministrator' --out-itf='spec/traces/obs_invalid_admin_all_mention_{seq}.itf.json' spec/state_machine.qnt
	$(QUINT) run --main=state_machine --invariant=AllInvariants --seed=117 --max-samples=10000 --n-traces=1 --max-steps=25 --observation='lastEvent.operation == ReadRemindStatus and lastEvent.decision == Allowed and lastEvent.expectedRemindEnabled and lastEvent.allMentionTarget' --out-itf='spec/traces/obs_read_remind_all_mention_{seq}.itf.json' spec/state_machine.qnt

.PHONY: e2e
e2e:
	pnpm --dir e2e test
