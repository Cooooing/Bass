.DEFAULT_GOAL := help

ROOT_DIR := $(abspath $(dir $(lastword $(MAKEFILE_LIST))))
APP_DIR := $(ROOT_DIR)/app
LINT_BINARY := $(ROOT_DIR)/.golangci-plugin/bin/bass-golangci-lint$(shell go env GOEXE)

# Auto-discover modules with Makefile under app.
MODULES ?= $(sort $(patsubst $(APP_DIR)/%/Makefile,%,$(wildcard $(APP_DIR)/*/Makefile)))
BFF_SERVERS ?= bff_bbs bff_bbs_admin bff_game_idle

IGNORE_ERROR ?= 0

include $(ROOT_DIR)/build/make/common.mk

# CI reads these values instead of maintaining a second service inventory.
.PHONY: ci-services ci-bff-servers
ci-services:
	@echo $(MODULES)

ci-bff-servers:
	@echo $(BFF_SERVERS)

# --- Root-only targets. ---

.PHONY: gen
gen: api
	@for module in $(MODULES); do \
		echo "---- [$$module] ----"; \
		$(MAKE) -C $(APP_DIR)/$$module gen IGNORE_ERROR=$(IGNORE_ERROR) || exit 1; \
	done

.PHONY: gen-clean
gen-clean: api-clean
	@for module in $(MODULES); do \
		echo "---- [$$module] ----"; \
		$(MAKE) -C $(APP_DIR)/$$module gen-clean IGNORE_ERROR=$(IGNORE_ERROR) || exit 1; \
	done

.PHONY: build
build:
	@for module in $(MODULES); do \
		echo "---- [$$module] ----"; \
		$(MAKE) -C $(APP_DIR)/$$module build IGNORE_ERROR=$(IGNORE_ERROR) || exit 1; \
	done

.PHONY: build-clean
build-clean:
	@for module in $(MODULES); do \
		echo "---- [$$module] ----"; \
		$(MAKE) -C $(APP_DIR)/$$module build-clean IGNORE_ERROR=$(IGNORE_ERROR) || exit 1; \
	done

.PHONY: doc
doc:
	@for module in $(BFF_SERVERS); do \
		echo "---- [$$module] ----"; \
		$(MAKE) -C $(APP_DIR)/$$module doc IGNORE_ERROR=$(IGNORE_ERROR) || exit 1; \
	done

.PHONY: doc-clean
doc-clean:
	@for module in $(BFF_SERVERS); do \
		echo "---- [$$module] ----"; \
		$(MAKE) -C $(APP_DIR)/$$module doc-clean IGNORE_ERROR=$(IGNORE_ERROR) || exit 1; \
	done

.PHONY: sdk
sdk:
	@for module in $(BFF_SERVERS); do \
		echo "---- [$$module] ----"; \
		$(MAKE) -C $(APP_DIR)/$$module sdk IGNORE_ERROR=$(IGNORE_ERROR) || exit 1; \
	done

.PHONY: sdk-clean
sdk-clean:
	@for module in $(BFF_SERVERS); do \
		echo "---- [$$module] ----"; \
		$(MAKE) -C $(APP_DIR)/$$module sdk-clean IGNORE_ERROR=$(IGNORE_ERROR) || exit 1; \
	done

.PHONY: lint go-lint lint-plugin proto-lint
# 完整质量门禁必须先收敛 Proto 契约与格式，再执行 Go 代码检查。
lint:
	@$(MAKE) proto-lint IGNORE_ERROR=$(IGNORE_ERROR)
	@$(MAKE) go-lint IGNORE_ERROR=$(IGNORE_ERROR)

go-lint: lint-plugin
	@$(foreach module,$(MODULES),echo "---- [$(module)] ----" && $(MAKE) -C $(APP_DIR)/$(module) lint IGNORE_ERROR=$(IGNORE_ERROR) && ) echo "[lint] all app modules passed"

# 定制插件也由自身产出的 linter 校验，避免质量门禁脱离被检查范围。
lint-plugin:
	@$(MAKE) -C $(APP_DIR)/$(firstword $(MODULES)) lint-toolchain IGNORE_ERROR=$(IGNORE_ERROR)
	@cd $(ROOT_DIR)/.golangci-plugin && $(LINT_BINARY) run --allow-parallel-runners --config $(ROOT_DIR)/.golangci.yml ./...

proto-lint:
	@cd $(ROOT_DIR)/.golangci-plugin && go run ./cmd/proto-contract-lint --root $(PROTO_DIR)
	@cd $(ROOT_DIR) && $(BUF) lint
	@$(BUF) format -w $(PROTO_DIR)
	@$(BUF) format -w $(APP_DIR)
	@$(BUF) format -w $(ROOT_DIR)/monolith

# --- Help ---
.PHONY: help
help:
	@echo "Available targets (all direct Make targets):"
	@echo ""
	@echo "Root:"
	@echo "  proto-lint            - validate Bass Proto contracts then format them in place"
	@echo "  go-lint               - auto-fix and check the custom Go linter and all app services"
	@echo "  lint                  - run proto-lint, then go-lint"
	@echo "  help                  - show this command list"
	@echo "  init                  - install pinned development tools"
	@echo "  api / api-clean       - generate / clean shared API code"
	@echo "  gen / gen-clean       - generate / clean all module code"
	@echo "  build / build-clean   - build / clean all app binaries"
	@echo "  doc / doc-clean       - generate / clean OpenAPI documents for all BFFs"
	@echo "  sdk / sdk-clean       - generate / clean SDKs for all BFFs"
	@echo ""
	@echo "App module (make -C app/<module> <target>):"
	@echo "  init                  - install pinned development tools (same global setup)"
	@echo "  api / api-clean       - generate / clean shared API code (same root artifact)"
	@echo "  gen / gen-clean       - generate / clean this module's code"
	@echo "  build / build-clean   - build / clean this module's binary"
	@echo "  cfg / cfg-clean       - generate / clean configuration protobuf code"
	@echo "  wire / wire-clean     - generate / clean Wire injection code"
	@echo "  lint                  - auto-fix then report unresolved issues"
	@echo ""
	@echo "Ent module only (badge, content, economy, game_idle, im, notify, platform, scheduler, user):"
	@echo "  ent / ent-clean       - generate / clean Ent data-access code"
	@echo ""
	@echo "BFF module only (make -C app/<bff> <target>):"
	@echo "  doc / doc-clean       - generate / clean OpenAPI document"
	@echo "  sdk / sdk-clean       - generate / clean all SDK languages"
	@echo ""
	@echo "Monolith (make -C monolith <target>):"
	@echo "  init                  - install pinned development tools (same global setup)"
	@echo "  api / api-clean       - generate / clean shared API code (same root artifact)"
	@echo "  gen / gen-clean       - generate / clean monolith code"
	@echo "  build / build-clean   - build / clean monolith binary"
	@echo "  cfg / cfg-clean       - generate / clean configuration protobuf code"
	@echo "  wire / wire-clean     - generate / clean Wire injection code"
	@echo ""
	@echo "Examples:"
	@echo "    make -C app/bff_bbs gen"
	@echo "    make -C app/user build"
	@echo "    make -C app/bff_bbs doc"
