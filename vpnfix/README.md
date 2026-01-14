# VPN Network Fixer

A simple Windows CLI tool that fixes VPN network conflicts and reverts all changes when you're done.

## The Problem

When your home network and office VPN both use the same subnet (e.g., 192.168.1.0/24), you can't access specific office machines. This tool fixes that by routing specific IPs through the VPN gateway.

## Quick Start

1. Place `vpnfix.exe` and `vpnfix.toml` in the same folder
2. Edit `vpnfix.toml` with your settings (or use the defaults)
3. **Run as Administrator** (right-click → Run as administrator)
4. When done, press **Ctrl+C** to revert all changes

## Usage

```
vpnfix.exe forti     # Apply FortiClient VPN fixes
vpnfix.exe cisco     # Apply Cisco AnyConnect fixes
vpnfix.exe list      # Show available profiles
vpnfix.exe --help    # Show help
```

## Example Output

```
[vpnfix] Starting Office FortiClient VPN profile...

[+] Backing up current network state...
    Routes: saved

[+] Adding route: 192.168.1.133 -> 192.168.1.203
[+] Adding route: 192.168.1.134 -> 192.168.1.203

[*] All fixes applied successfully!
[*] Press Ctrl+C to revert changes and exit...

^C
[!] Caught interrupt signal, reverting changes...

[+] Removing route: 192.168.1.133
[+] Removing route: 192.168.1.134

[*] All changes reverted. Goodbye!
```

## Configuration (vpnfix.toml)

```toml
[forti]
name = "Office FortiClient VPN"
description = "Fix subnet conflict with home network"

  [forti.routes]
  gateway = "192.168.1.203"    # Your VPN gateway IP
  ips = ["192.168.1.133", "192.168.1.134"]  # IPs to route through VPN

[cisco]
name = "Cisco AnyConnect VPN"

  [cisco.dns]
  adapter = "Wi-Fi"
  servers = ["8.8.8.8", "8.8.4.4"]

  [cisco.mtu]
  adapter = "Wi-Fi"
  value = 1400

  [cisco.disable_adapters]
  names = ["VMware Network Adapter VMnet1", "VMware Network Adapter VMnet8"]
```

## What Each Profile Can Do

| Feature              | Description                                                   |
| -------------------- | ------------------------------------------------------------- |
| **Routes**           | Add static routes for specific IPs through VPN gateway        |
| **DNS**              | Change DNS servers on a network adapter                       |
| **MTU**              | Adjust MTU size (helps with VPN packet issues)                |
| **Disable Adapters** | Temporarily disable conflicting adapters (VMware, VirtualBox) |

## Safety

- **All changes are temporary** - Press Ctrl+C and everything reverts
- **No permanent modifications** - Your network config stays safe
- **Works offline** - No internet required to run

## Troubleshooting

**"Not running as administrator"**
→ Right-click vpnfix.exe → Run as administrator

**"Configuration file not found"**
→ Make sure vpnfix.toml is in the same folder as vpnfix.exe

**"Adapter not found"**
→ Check the exact adapter name in Network Connections (ncpa.cpl)

## Manual Revert (if tool crashes)

If the tool crashes without reverting, run these commands as Administrator:

```batch
# Remove routes
route delete 192.168.1.133
route delete 192.168.1.134

# Restore DNS to DHCP
netsh interface ipv4 set dnsservers "Wi-Fi" dhcp

# Restore MTU (default 1500)
netsh interface ipv4 set subinterface "Wi-Fi" mtu=1500 store=persistent

# Re-enable adapters
netsh interface set interface "VMware Network Adapter VMnet1" admin=enabled
```

## License

MIT
