{
  config,
  lib,
  pkgs,
  ...
}:

let
  cfg = config.services.cmuvpn;

  credentials = pkgs.writeShellScript "cmuvpn-credentials" ''
    printf '%s\0%s\0%s\0' \
      ${lib.escapeShellArg cfg.username} \
      "$(cat ${lib.escapeShellArg cfg.passwordFile})" \
      "$(cat ${lib.escapeShellArg cfg.privateKeyFile})"
  '';
in
{
  options.services.cmuvpn = {
    enable = lib.mkEnableOption "the CMU VPN tunnel";

    package = lib.mkOption {
      type = lib.types.package;
      default = pkgs.cmuvpn;
      defaultText = lib.literalExpression "pkgs.cmuvpn";
      description = "cmuvpn package";
    };

    server = lib.mkOption {
      type = lib.types.str;
      default = "vpn.cmu.edu";
      description = "VPN concentrator hostname";
    };

    group = lib.mkOption {
      type = lib.types.str;
      default = "Student VPN";
      description = "Tunnel group alias";
    };

    interface = lib.mkOption {
      type = lib.types.str;
      default = "cmu0";
      description = "Tunnel device name";
    };

    username = lib.mkOption {
      type = lib.types.str;
      description = "Andrew userID";
    };

    passwordFile = lib.mkOption {
      type = lib.types.str;
      description = "File with the Andrew password";
    };

    privateKeyFile = lib.mkOption {
      type = lib.types.str;
      description = "File with the Duo passkey key (PKCS#8 PEM)";
    };

    vpncScript = lib.mkOption {
      type = lib.types.str;
      default = "${cfg.package}/bin/cmuvpn-vpnc-script-policy-routing";
      defaultText = lib.literalExpression ''"''${config.services.cmuvpn.package}/bin/cmuvpn-vpnc-script-policy-routing"'';
      description = "vpnc-script for openconnect";
    };

    gateway = {
      enable = lib.mkEnableOption "subnet-gateway routing";

      ingressInterface = lib.mkOption {
        type = lib.types.str;
        default = "tailscale0";
        description = "Ingress interface for forwarded traffic";
      };
    };
  };

  config = lib.mkIf cfg.enable {
    systemd.services.cmuvpn = {
      description = "CMU VPN tunnel (openconnect via cmuvpn)";
      after = [ "network-online.target" ];
      wants = [ "network-online.target" ];
      wantedBy = [ "multi-user.target" ];

      environment = lib.mkIf cfg.gateway.enable {
        CMUVPN_GATEWAY_IIF = cfg.gateway.ingressInterface;
      };

      path = [
        cfg.package
        pkgs.openconnect
        pkgs.iproute2
        pkgs.iptables
      ];

      serviceConfig = {
        ExecStart = pkgs.writeShellScript "cmuvpn-up" ''
          set -euo pipefail
          ${credentials} \
            | cmuvpn-auth -server ${lib.escapeShellArg cfg.server} -group ${lib.escapeShellArg cfg.group} \
            | cmuvpn -vpnc-script ${lib.escapeShellArg cfg.vpncScript} -interface ${lib.escapeShellArg cfg.interface}
        '';
        Restart = "always";
        RestartSec = "10s";
      };
    };
  };
}
