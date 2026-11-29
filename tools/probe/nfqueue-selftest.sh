#!/bin/sh
set -eu

readonly TEST_QUEUE=4242
readonly TEST_UID=100000
readonly TEST_PORT=9
readonly TEST_DESTINATION=1.1.1.1
readonly DEADMAN_UNIT=sailsnitch-deadman
readonly DEADMAN_SECONDS=120
readonly LISTENER_SECONDS=20
readonly LISTENER_BIND_ATTEMPTS=10
readonly QUEUE_STATUS=/proc/net/netfilter/nfnetlink_queue
readonly LISTENER_LOG=/tmp/sailsnitch-nfq-echo.log
readonly REMOVE_RULE_COMMAND=--remove-test-rule

emit() {
	printf '%s=%s\n' "$1" "$2"
}

require_root() {
	if [ "$(id -u)" -ne 0 ]; then
		echo "run as root" >&2
		exit 1
	fi
}

change_test_rule() {
	iptables -t mangle "$1" OUTPUT -m owner --uid-owner "$TEST_UID" -p udp --dport "$TEST_PORT" \
		-j NFQUEUE --queue-num "$TEST_QUEUE" --queue-bypass
}

remove_test_rule() {
	change_test_rule -D 2>/dev/null || true
}

arm_deadman() {
	systemd-run --quiet --unit="$DEADMAN_UNIT" --on-active="$DEADMAN_SECONDS" \
		/bin/sh "$(readlink -f "$0")" "$REMOVE_RULE_COMMAND"
	emit selftest.deadman_armed "${DEADMAN_SECONDS}s"
}

disarm_deadman() {
	systemctl stop "$DEADMAN_UNIT.timer" 2>/dev/null || true
}

cleanup() {
	remove_test_rule
	disarm_deadman
}

start_listener() {
	"$1" -queue "$TEST_QUEUE" -for "${LISTENER_SECONDS}s" >"$LISTENER_LOG" 2>&1 &
	listener_pid=$!
	wait_for_listener_bound
}

wait_for_listener_bound() {
	attempt=0
	while [ "$attempt" -lt "$LISTENER_BIND_ATTEMPTS" ]; do
		if grep -q '^nfq.bound=' "$LISTENER_LOG"; then
			return 0
		fi
		attempt=$((attempt + 1))
		sleep 0.5
	done
	echo "listener did not bind" >&2
	return 1
}

stop_listener() {
	sleep 1
	kill "$listener_pid" 2>/dev/null || true
	wait "$listener_pid" || true
	sed 's/^/selftest.listener: /' "$LISTENER_LOG"
}

send_test_packet_as_test_uid() {
	python3 -I -c 'import os, socket, sys
os.setgid(int(sys.argv[1]))
os.setuid(int(sys.argv[1]))
socket.socket(socket.AF_INET, socket.SOCK_DGRAM).sendto(b"x", (sys.argv[2], int(sys.argv[3])))' \
		"$TEST_UID" "$TEST_DESTINATION" "$TEST_PORT"
}

report_rule_counter() {
	emit selftest.rule_packets "$(iptables -t mangle -L OUTPUT -v -x -n |
		awk -v queue="$TEST_QUEUE" '$3 == "NFQUEUE" && $0 ~ ("num " queue) { print $1 }')"
}

report_queue_status() {
	status=$(awk -v queue="$TEST_QUEUE" '$1 == queue' "$QUEUE_STATUS" 2>/dev/null)
	emit selftest.queue_status "${status:-unbound}"
}

run_selftest() {
	listener=$1
	trap cleanup EXIT
	arm_deadman
	change_test_rule -I
	if [ -n "$listener" ]; then
		emit selftest.mode listener
		start_listener "$listener"
	else
		emit selftest.mode bypass
	fi
	send_test_packet_as_test_uid
	report_rule_counter
	report_queue_status
	if [ -n "$listener" ]; then
		stop_listener
	fi
	remove_test_rule
	emit selftest.rule_removed yes
}

main() {
	require_root
	if [ "${1:-}" = "$REMOVE_RULE_COMMAND" ]; then
		remove_test_rule
		return
	fi
	run_selftest "${1:-}"
}

main "$@"
