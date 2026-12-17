# Agentchi: Linux build uses GTK3 + WebKitGTK 4.1 (Linux Mint 22 / Ubuntu 24.04).
TAGS := gtk3

.PHONY: deps run build test vet fmt deb
deps: ## Install Linux build dependencies (Debian/Ubuntu/Mint)
	sudo apt-get install -y build-essential pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev

run: ## Run the app
	go run -tags $(TAGS) .

build: ## Build ./bin/agentchi
	go build -tags $(TAGS) -o bin/agentchi .

test: ## Run unit tests (pure Go packages, no GUI needed)
	go test ./internal/...

vet:
	go vet -tags $(TAGS) ./...

fmt:
	gofmt -l -w .

deb: ## Build dist/agentchi_<version>_amd64.deb (VERSION=1.2.3 to override git describe)
	packaging/build-deb.sh $(VERSION)
