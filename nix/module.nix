{
  config,
  lib,
  pkgs,
  ...
}:

let
  cfg = config.services.umvpn;

  credentials = pkgs.writeShellScript "umvpn-credentials" ''
    printf '%s\0%s\0%s\0' \
      ${lib.escapeShellArg cfg.username} \
      "$(cat ${lib.escapeShellArg cfg.passwordFile})" \
      "$(cat ${lib.escapeShellArg cfg.privateKeyFile})"
  '';
in
{
  options.services.umvpn = {
    enable = lib.mkEnableOption "headless CMU VPN tunnel via openconnect";

    package = lib.mkOption {
      type = lib.types.package;
      default = pkgs.umvpn;
      defaultText = lib.literalExpression "pkgs.umvpn";
      description = "Package providing umvpn, umvpn-auth, and the vpnc-script.";
    };

    server = lib.mkOption {
      type = lib.types.str;
      default = "vpn.cmu.edu";
      description = "VPN concentrator hostname.";
    };

    group = lib.mkOption {
      type = lib.types.str;
      default = "Full VPN";
      description = "Tunnel group alias to request.";
    };

    interface = lib.mkOption {
      type = lib.types.str;
      default = "cmu0";
      description = "Name of the tunnel device.";
    };

    username = lib.mkOption {
      type = lib.types.str;
      description = "Andrew userID of the service account.";
    };

    passwordFile = lib.mkOption {
      type = lib.types.str;
      description = "Path to a file containing the Andrew password.";
    };

    privateKeyFile = lib.mkOption {
      type = lib.types.str;
      description = "Path to a file containing the Duo passkey private key (PKCS#8 PEM).";
    };

    vpncScript = lib.mkOption {
      type = lib.types.str;
      default = "${cfg.package}/bin/umvpn-vpnc-script-policy-routing";
      defaultText = lib.literalExpression ''"''${config.services.umvpn.package}/bin/umvpn-vpnc-script-policy-routing"'';
      description = "vpnc-script that openconnect delegates routing to.";
    };
  };

  config = lib.mkIf cfg.enable {
    systemd.services.umvpn = {
      description = "CMU VPN tunnel (openconnect via umvpn)";
      after = [ "network-online.target" ];
      wants = [ "network-online.target" ];
      wantedBy = [ "multi-user.target" ];

      path = [
        cfg.package
        pkgs.openconnect
        pkgs.iproute2
      ];

      serviceConfig = {
        ExecStart = pkgs.writeShellScript "umvpn-up" ''
          set -euo pipefail
          ${credentials} \
            | umvpn-auth -server ${lib.escapeShellArg cfg.server} -group ${lib.escapeShellArg cfg.group} \
            | umvpn -vpnc-script ${lib.escapeShellArg cfg.vpncScript} -interface ${lib.escapeShellArg cfg.interface}
        '';
        Restart = "always";
        RestartSec = "10s";
      };
    };
  };
}
