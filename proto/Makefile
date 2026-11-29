DAEMON_PROTOCOL_DIR := ../daemon/ui/protocol

all: $(DAEMON_PROTOCOL_DIR)/ui.pb.go

$(DAEMON_PROTOCOL_DIR)/ui.pb.go: ui.proto
	protoc -I. ui.proto \
		--go_out=$(DAEMON_PROTOCOL_DIR) --go_opt=paths=source_relative \
		--go-grpc_out=$(DAEMON_PROTOCOL_DIR) --go-grpc_opt=paths=source_relative

clean:
	rm -f $(DAEMON_PROTOCOL_DIR)/ui.pb.go $(DAEMON_PROTOCOL_DIR)/ui_grpc.pb.go

.PHONY: all clean
