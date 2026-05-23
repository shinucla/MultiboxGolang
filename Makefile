# Cross-compile Windows binary from Linux/WSL (no CGO).
APP      := multibox
CMD      := ./cmd/multibox
OUT_DIR  := dist
GOOS     := windows
GOARCH   := amd64
BUILD_TIME := $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS  := -s -w -X main.version=$(BUILD_TIME)
WIN_DEPLOY_DIR ?= /mnt/c/MultiboxGolang

.PHONY: all windows deploy deploy-addon addon clean test lint

all: windows addon

windows:
	@mkdir -p $(OUT_DIR)
	GOOS=$(GOOS) GOARCH=$(GOARCH) CGO_ENABLED=0 go build -ldflags="$(LDFLAGS)" -o $(OUT_DIR)/$(APP).exe $(CMD)
	cp config.json.example $(OUT_DIR)/config.json.example
	cp run.bat $(OUT_DIR)/run.bat
	echo $(BUILD_TIME) > $(OUT_DIR)/VERSION.txt
	@echo "Built $(OUT_DIR)/$(APP).exe version $(BUILD_TIME)"

addon:
	@mkdir -p $(OUT_DIR)/addon
	cp -r addon/MultiboxControl $(OUT_DIR)/addon/

deploy: windows addon
	@DEST="$(WIN_DEPLOY_DIR)"; \
	if [ ! -d /mnt/c ]; then \
		echo "WSL /mnt/c not found; exe is at $(OUT_DIR)/$(APP).exe only"; \
		exit 1; \
	fi; \
	mkdir -p "$$DEST"; \
	cp $(OUT_DIR)/$(APP).exe $(OUT_DIR)/run.bat $(OUT_DIR)/VERSION.txt $(OUT_DIR)/config.json.example "$$DEST/"; \
	cp -r $(OUT_DIR)/addon "$$DEST/"; \
	if [ -f config.json ]; then cp config.json "$$DEST/"; fi; \
	echo "Deployed to $$DEST"; \
	echo "In PowerShell: cd C:\\MultiboxGolang && .\\multibox.exe -deploy-addon -config config.json"

deploy-addon: deploy
	@echo "Run multibox.exe -deploy-addon on Windows to copy addon into WoW"

test:
	go test ./...

lint:
	go vet ./...

clean:
	rm -rf $(OUT_DIR)
