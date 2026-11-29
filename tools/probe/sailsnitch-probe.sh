#!/bin/sh
set -u

readonly KERNEL_CONFIG=/proc/config.gz
readonly KERNEL_CONFIG_KEYS='NETFILTER_NETLINK_QUEUE NETFILTER_XT_TARGET_NFQUEUE NETFILTER_XT_MATCH_OWNER NETFILTER_XT_MATCH_CONNTRACK NETFILTER_XT_MATCH_CGROUP IP_NF_MANGLE IP6_NF_MANGLE NF_CT_NETLINK NETFILTER_NETLINK_GLUE_CT INET_DIAG INET_UDP_DIAG INET_DIAG_DESTROY BPF_SYSCALL CGROUP_BPF BPF_JIT DEBUG_INFO_BTF KPROBES KPROBE_EVENTS BPF_EVENTS AUDIT CGROUPS MODULES'
readonly NETFILTER_MODULE_PATTERN='^(nfnetlink|nf_conntrack|xt_)'
readonly NETFILTER_TABLES='mangle filter'
readonly SAILJAIL_PERMISSIONS_DIR=/etc/sailjail/permissions
readonly SAILJAILD_SERVICE=org.sailfishos.sailjaild1
readonly SAILJAILD_PATH=/org/sailfishos/sailjaild1
readonly PACKAGES='qt5-qtcore sailfishsilica-qt5 nemo-qml-plugin-notifications-qt5 iptables firejail sailjail mapplauncherd'

emit() {
	printf '%s=%s\n' "$1" "$2"
}

join_lines() {
	paste -sd, -
}

is_root() {
	[ "$(id -u)" -eq 0 ]
}

probe_context() {
	emit probe.uid "$(id -u)"
	emit os.version_id "$(sed -n 's/^VERSION_ID=//p' /etc/os-release)"
}

probe_kernel() {
	emit kernel.release "$(uname -r)"
	if [ -r "$KERNEL_CONFIG" ]; then
		emit kernel.ikconfig yes
		probe_kernel_config
	else
		emit kernel.ikconfig no
	fi
}

probe_kernel_config() {
	config=$(zcat "$KERNEL_CONFIG")
	for key in $KERNEL_CONFIG_KEYS; do
		value=$(printf '%s\n' "$config" | sed -n "s/^CONFIG_${key}=//p")
		emit "cfg.$key" "${value:-unset}"
	done
}

probe_modules() {
	loaded=$(cut -d' ' -f1 /proc/modules | grep -E "$NETFILTER_MODULE_PATTERN" | sort | join_lines)
	emit modules.netfilter_loaded "${loaded:-none}"
}

probe_cgroups() {
	emit cgroup.v2_mount "$(awk '$3 == "cgroup2" { print $2 }' /proc/mounts | join_lines)"
	emit cgroup.v1_hierarchies "$(awk '$3 == "cgroup" { sub(".*/", "", $2); print $2 }' /proc/mounts | join_lines)"
	if grep -q 'name=booster' /proc/mounts; then
		emit cgroup.booster_hierarchy yes
	else
		emit cgroup.booster_hierarchy no
	fi
}

probe_sailjail() {
	emit sailjail.permissions "$(find "$SAILJAIL_PERMISSIONS_DIR" -maxdepth 1 -name '*.permission' -exec basename {} .permission \; | sort | join_lines)"
	emit sailjail.internet_net_directive "$(sed -n 's/^ignore net //p; s/^net //p' "$SAILJAIL_PERMISSIONS_DIR/Internet.permission" | join_lines)"
	emit sailjail.internet_protocol "$(sed -n 's/^protocol //p' "$SAILJAIL_PERMISSIONS_DIR/Internet.permission")"
	emit sailjail.applications "$(list_sailjail_applications)"
	emit firejail.version "$(firejail --version 2>/dev/null | sed -n '1s/^firejail version //p')"
}

list_sailjail_applications() {
	dbus-send --system --print-reply --dest="$SAILJAILD_SERVICE" "$SAILJAILD_PATH" "$SAILJAILD_SERVICE.GetApplications" 2>/dev/null |
		sed -n 's/^ *string "\(.*\)"$/\1/p' | sort | join_lines
}

probe_packages() {
	for package in $PACKAGES; do
		version=$(rpm -q --qf '%{VERSION}-%{RELEASE}' "$package" 2>/dev/null) || version=missing
		emit "pkg.$package" "$version"
	done
}

probe_iptables_versions() {
	emit iptables.version "$(iptables -V)"
	emit ip6tables.version "$(ip6tables -V)"
}

probe_iptables_tables() {
	for family in iptables ip6tables; do
		for table in $NETFILTER_TABLES; do
			"$family-save" -t "$table" | summarize_iptables_save "$family.$table"
		done
	done
}

summarize_iptables_save() {
	awk -v prefix="$1" '
		/^:/ {
			chain = substr($1, 2)
			order[++count] = chain
			policy[chain] = $2
			rules[chain] = 0
		}
		/^-A / {
			chain = $2
			rules[chain]++
			for (field = 3; field < NF; field++) {
				if ($field == "-j" || $field == "-g") {
					add_target(chain, $(field + 1))
				}
			}
		}
		function add_target(chain, target) {
			if (index("," targets[chain] ",", "," target ",") == 0) {
				targets[chain] = targets[chain] (targets[chain] == "" ? "" : ",") target
			}
		}
		END {
			for (position = 1; position <= count; position++) {
				chain = order[position]
				printf "%s.%s.policy=%s\n", prefix, chain, policy[chain]
				printf "%s.%s.rules=%d\n", prefix, chain, rules[chain]
				printf "%s.%s.targets=%s\n", prefix, chain, targets[chain]
			}
		}'
}

probe_socket_diag() {
	probe_socket_owners tcp --tcp
	probe_socket_owners udp --udp
}

probe_socket_owners() {
	sockets=$(ss "$2" --all --numeric --processes --no-header)
	emit "sockdiag.$1.sockets" "$(printf '%s\n' "$sockets" | grep -c .)"
	emit "sockdiag.$1.with_owner" "$(printf '%s\n' "$sockets" | grep -c 'users:(')"
}

probe_root_only() {
	probe_iptables_versions
	probe_iptables_tables
	probe_socket_diag
}

main() {
	probe_context
	probe_kernel
	probe_modules
	probe_cgroups
	probe_sailjail
	probe_packages
	if is_root; then
		probe_root_only
	fi
}

main "$@"
