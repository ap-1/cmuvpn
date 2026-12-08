# cmuvpn

Headless sign-in to CMU VPN and Google Workspace

Forked from [umvpn](https://codeberg.org/wolverines/umvpn) by Runxi Yu.

1. Go to [2fa.cmu.edu](https://2fa.cmu.edu).
2. Press Manage Devices.
3. In Duo, add a new Touch ID device (not Security key).
4. Save the passkey in a password manager that can export it as PEM, such as the Bitwarden or KeePassXC browser extension.

The commands below require this passkey.

## Usage

```sh
creds() { printf '%s\0%s\0%s\0' andrewid "$(cat password)" "$(cat passkey.pem)"; }

# Connect to the VPN
creds | cmuvpn-auth | sudo cmuvpn

# Get a Google Workspace session for other programs
creds | cmuvpn-cookies https://www.google.com/a/andrew.cmu.edu/ServiceLogin > cookies.txt
```

See `man/` for options.

### NixOS

```nix
{
  imports = [ cmuvpn.nixosModules.default ];
  nixpkgs.overlays = [ cmuvpn.overlays.default ];

  services.cmuvpn = {
    enable = true;
    username = "andrewid";
    passwordFile = "/run/secrets/andrew-password";
    privateKeyFile = "/run/secrets/duo-passkey";
  };
}
```
