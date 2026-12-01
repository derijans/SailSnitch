%global debug_package %{nil}
%{!?_unitdir: %global _unitdir %{_prefix}/lib/systemd/system}
%global confdir %{_sysconfdir}/sailsnitch
%global helperdir %{_libexecdir}/sailsnitch
%global statedir %{_localstatedir}/lib/sailsnitch

Name:           sailsnitch-daemon
Version:        0.1.0
Release:        1
Summary:        Root daemon of the SailSnitch application firewall
License:        GPL-3.0-or-later
Source0:        sailsnitch-%{version}.tar.gz
ExclusiveArch:  aarch64
BuildRequires:  golang >= 1.27
BuildRequires:  make
Requires:       iptables
Requires:       iptables-ipv6
Requires:       systemd
Requires(pre):  shadow-utils
Requires(post): shadow-utils
Requires(post): systemd
Requires(post): iptables
Requires(post): iptables-ipv6
Requires(preun): systemd
Requires(postun): systemd
Requires(postun): shadow-utils

%description
The daemon queues new outbound connections with NFQUEUE, finds the app that
opened each one and applies the user's rules. Connections without a rule are
asked about through the SailSnitch session agent. The daemon is a fork of the
OpenSnitch daemon for Sailfish OS.

%prep
%setup -q -n sailsnitch-%{version}

%build
%make_build -C daemon build GO_LDFLAGS="-s -w"

%check
make -C daemon test

%install
install -D -m 0755 daemon/sailsnitchd %{buildroot}%{_bindir}/sailsnitchd
install -D -m 0644 packaging/systemd/sailsnitchd.service %{buildroot}%{_unitdir}/sailsnitchd.service
install -D -m 0755 packaging/scripts/sailsnitch-sessions %{buildroot}%{helperdir}/sessions
install -D -m 0755 packaging/scripts/sailsnitch-save-vanilla-firewall \
  %{buildroot}%{helperdir}/save-vanilla-firewall
install -d -m 0700 %{buildroot}%{confdir}/rules %{buildroot}%{confdir}/tasks
install -m 0600 daemon/data/default-config.json daemon/data/system-fw.json \
  daemon/data/network_aliases.json %{buildroot}%{confdir}/
install -m 0600 daemon/data/rules/*.json %{buildroot}%{confdir}/rules/
install -m 0600 daemon/data/tasks/tasks.json %{buildroot}%{confdir}/tasks/

%pre
getent group sailsnitch >/dev/null || groupadd -r sailsnitch

%post
%{helperdir}/sessions add-to-socket-group
if [ "$1" -eq 1 ]; then
  %{helperdir}/save-vanilla-firewall || :
fi
systemctl daemon-reload || :
if [ "$1" -eq 1 ]; then
  systemctl enable --now sailsnitchd.service || :
else
  systemctl try-restart sailsnitchd.service || :
fi

%preun
if [ "$1" -eq 0 ]; then
  systemctl --no-reload disable --now sailsnitchd.service || :
  %{_bindir}/sailsnitchd -remove-interception-rules || :
fi

%postun
systemctl daemon-reload || :
if [ "$1" -eq 0 ]; then
  rm -rf %{confdir} /run/sailsnitch %{statedir}
  groupdel sailsnitch || :
fi

%files
%license LICENSE
%doc daemon/UPSTREAM.md
%{_bindir}/sailsnitchd
%{_unitdir}/sailsnitchd.service
%dir %{helperdir}
%{helperdir}/sessions
%{helperdir}/save-vanilla-firewall
%dir %attr(0700,root,root) %{confdir}
%dir %attr(0700,root,root) %{confdir}/rules
%dir %attr(0700,root,root) %{confdir}/tasks
%config(noreplace) %attr(0600,root,root) %{confdir}/*.json
%config(noreplace) %attr(0600,root,root) %{confdir}/rules/*.json
%config(noreplace) %attr(0600,root,root) %{confdir}/tasks/tasks.json
