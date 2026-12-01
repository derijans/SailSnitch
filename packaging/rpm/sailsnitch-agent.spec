%global debug_package %{nil}
%{!?_userunitdir: %global _userunitdir %{_prefix}/lib/systemd/user}
%global sessions %{_libexecdir}/sailsnitch/sessions

Name:           sailsnitch-agent
Version:        0.1.0
Release:        1
Summary:        Session agent of the SailSnitch application firewall
License:        GPL-3.0-or-later
Source0:        sailsnitch-%{version}.tar.gz
ExclusiveArch:  aarch64
BuildRequires:  golang >= 1.27
BuildRequires:  make
Requires:       sailsnitch-daemon = %{version}
Requires(post): sailsnitch-daemon
Requires(post): systemd
Requires(preun): sailsnitch-daemon
Requires(preun): systemd
Requires(postun): sailsnitch-daemon
Requires(postun): systemd

%description
The agent runs in the user session. It serves the daemon's UI socket,
shows a notification for each connection question and exports the agent on
the session bus for the SailSnitch app.

%prep
%setup -q -n sailsnitch-%{version}

%build
%make_build -C agent build GO_LDFLAGS="-s -w"

%check
make -C agent test

%install
install -D -m 0755 agent/sailsnitch-agent %{buildroot}%{_bindir}/sailsnitch-agent
install -D -m 0644 packaging/systemd/sailsnitch-agent.service \
  %{buildroot}%{_userunitdir}/sailsnitch-agent.service

%post
systemctl --global enable sailsnitch-agent.service || :
if [ "$1" -ge 2 ]; then
  %{sessions} systemctl daemon-reload
  %{sessions} systemctl try-restart sailsnitch-agent.service
fi

%preun
if [ "$1" -eq 0 ]; then
  systemctl --global disable sailsnitch-agent.service || :
  %{sessions} systemctl stop sailsnitch-agent.service
fi

%postun
if [ "$1" -eq 0 ]; then
  %{sessions} systemctl daemon-reload
  %{sessions} remove-home-files .config/sailsnitch-agent
fi

%files
%license LICENSE
%{_bindir}/sailsnitch-agent
%{_userunitdir}/sailsnitch-agent.service
