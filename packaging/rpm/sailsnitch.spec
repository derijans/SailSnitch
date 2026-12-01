%global appbuild build-app
%global sessions %{_libexecdir}/sailsnitch/sessions

Name:       sailsnitch
Summary:    Prompts, rules and settings of the outbound application firewall
Version:    0.1.0
Release:    1
License:    GPL-3.0-or-later
Source0:    %{name}-%{version}.tar.gz
Requires:   sailfishsilica-qt5 >= 0.10.9
Requires:   sailjail
Requires:   sailsnitch-agent = %{version}
Requires(postun): sailsnitch-daemon
BuildRequires:  pkgconfig(sailfishapp) >= 1.0.2
BuildRequires:  pkgconfig(Qt5Core)
BuildRequires:  pkgconfig(Qt5DBus)
BuildRequires:  pkgconfig(Qt5Network)
BuildRequires:  pkgconfig(Qt5Qml)
BuildRequires:  pkgconfig(Qt5Quick)
BuildRequires:  pkgconfig(Qt5Test)
BuildRequires:  desktop-file-utils
BuildRequires:  cmake >= 3.19

%description
Silica app for the SailSnitch outbound firewall. It answers connection
questions and shows and edits rules, recent connections and settings through
the SailSnitch agent.

%prep
%setup -q -n %{name}-%{version}

%build
%cmake -S app -B %{appbuild}
%make_build -C %{appbuild}

%install
%make_install -C %{appbuild}
desktop-file-install --delete-original \
  --dir %{buildroot}%{_datadir}/applications \
  %{buildroot}%{_datadir}/applications/*.desktop

%check
ctest --test-dir %{appbuild} --output-on-failure

%postun
if [ "$1" -eq 0 ]; then
  %{sessions} remove-home-files .cache/org.sailsnitch .config/org.sailsnitch .local/share/org.sailsnitch
fi

%files
%license LICENSE
%{_bindir}/%{name}
%{_datadir}/%{name}
%{_datadir}/applications/%{name}.desktop
%config %{_sysconfdir}/sailjail/permissions/SailSnitch.permission
%{_datadir}/icons/hicolor/*/apps/%{name}.png
