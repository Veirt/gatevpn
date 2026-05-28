# GateVPN

GateVPN is a small terminal app for connecting to VPN Gate servers on Linux.

It uses NetworkManager and imports the server's OpenVPN profile as a temporary
connection.

## Requirements

- NetworkManager (`nmcli`)
- NetworkManager OpenVPN plugin

Install the plugin with your distro package manager:

```bash
# Debian / Ubuntu
sudo apt install network-manager-openvpn

# Fedora
sudo dnf install NetworkManager-openvpn

# Arch
sudo pacman -S networkmanager-openvpn
```

## Run

```bash
go run ./cmd/gatevpn
```

## Keys

- `↑/↓` or `j/k` — move selection
- `Enter` — connect
- `/` — filter servers
- `Esc` — leave filter or help
- `d` — disconnect
- `r` — refresh
- `?` — help
- `q` — quit

## Acknowledgement

GateVPN was inspired by [Hayao0819/nm-vpngate](https://github.com/Hayao0819/nm-vpngate).
