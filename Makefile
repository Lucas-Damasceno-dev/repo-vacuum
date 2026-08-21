.PHONY: build test run clean help

BINARY_NAME=repo-vacuum
BIN_DIR=bin

help:
	@echo "Comandos disponíveis:"
	@echo "  make build   - Compila o binário em $(BIN_DIR)/$(BINARY_NAME)"
	@echo "  make test    - Executa os testes unitários"
	@echo "  make run     - Compila e executa a TUI"
	@echo "  make clean   - Remove binários gerados"

build:
	@mkdir -p $(BIN_DIR)
	go build -o $(BIN_DIR)/$(BINARY_NAME) cmd/main.go

test:
	go test -race -v ./...

run: build
	./$(BIN_DIR)/$(BINARY_NAME)

clean:
	rm -rf $(BIN_DIR)
