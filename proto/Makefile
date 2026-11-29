DAEMON_PROTOCOL_DIR := ../daemon/ui/protocol
AGENT_PROTOCOL_DIR := ../agent/internal/protocol
AGENT_PROTOCOL_PACKAGE := sailsnitch/agent/internal/protocol

all: $(DAEMON_PROTOCOL_DIR)/ui.pb.go $(AGENT_PROTOCOL_DIR)/ui.pb.go

$(DAEMON_PROTOCOL_DIR)/ui.pb.go: ui.proto
	protoc -I. ui.proto \
		--go_out=$(DAEMON_PROTOCOL_DIR) --go_opt=paths=source_relative \
		--go-grpc_out=$(DAEMON_PROTOCOL_DIR) --go-grpc_opt=paths=source_relative

$(AGENT_PROTOCOL_DIR)/ui.pb.go: ui.proto
	mkdir -p $(AGENT_PROTOCOL_DIR)
	protoc -I. ui.proto \
		--go_out=$(AGENT_PROTOCOL_DIR) --go_opt=paths=source_relative --go_opt=Mui.proto=$(AGENT_PROTOCOL_PACKAGE) \
		--go-grpc_out=$(AGENT_PROTOCOL_DIR) --go-grpc_opt=paths=source_relative --go-grpc_opt=Mui.proto=$(AGENT_PROTOCOL_PACKAGE)

clean:
	rm -f $(DAEMON_PROTOCOL_DIR)/ui.pb.go $(DAEMON_PROTOCOL_DIR)/ui_grpc.pb.go
	rm -f $(AGENT_PROTOCOL_DIR)/ui.pb.go $(AGENT_PROTOCOL_DIR)/ui_grpc.pb.go

.PHONY: all clean
