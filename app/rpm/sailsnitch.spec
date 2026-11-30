Name:       sailsnitch
Summary:    SailSnitch application firewall app
Version:    0.1.0
Release:    1
License:    GPL-3.0-or-later
Source0:    %{name}-%{version}.tar.bz2
Requires:   sailfishsilica-qt5 >= 0.10.9
Requires:   sailjail
BuildRequires:  pkgconfig(sailfishapp) >= 1.0.2
BuildRequires:  pkgconfig(Qt5Core)
BuildRequires:  pkgconfig(Qt5DBus)
BuildRequires:  pkgconfig(Qt5Network)
BuildRequires:  pkgconfig(Qt5Qml)
BuildRequires:  pkgconfig(Qt5Quick)
BuildRequires:  pkgconfig(Qt5Test)
BuildRequires:  desktop-file-utils
BuildRequires:  cmake

%description
Silica app for the SailSnitch outbound firewall. It lists rules and recent
connections and answers connection questions through the SailSnitch agent.

%prep
%setup -q -n %{name}-%{version}

%build
%cmake
%make_build

%install
%make_install
desktop-file-install --delete-original \
  --dir %{buildroot}%{_datadir}/applications \
  %{buildroot}%{_datadir}/applications/*.desktop

%check
ctest --output-on-failure

%files
%{_bindir}/%{name}
%{_datadir}/%{name}
%{_datadir}/applications/%{name}.desktop
%config %{_sysconfdir}/sailjail/permissions/SailSnitch.permission
%{_datadir}/icons/hicolor/*/apps/%{name}.png
