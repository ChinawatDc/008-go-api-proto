.PHONY: proto proto-clean tidy

PROTO_DIR=proto
GEN_DIR=gen/go

proto:
	@echo ">> generating protobuf..."
	protoc -I $(PROTO_DIR) \
		--go_out=$(GEN_DIR) \
		--go_opt=paths=source_relative \
		$(PROTO_DIR)/orgchart/v1/orgchart.proto
	@echo ">> done"

proto-clean:
	@echo ">> cleaning generated files..."
	rm -rf $(GEN_DIR)/orgchart
	@echo ">> done"

tidy:
	go mod tidy
