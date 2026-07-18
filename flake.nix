{
  description = "Headless CMU VPN authentication for openconnect";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    treefmt-nix.url = "github:numtide/treefmt-nix";
    treefmt-nix.inputs.nixpkgs.follows = "nixpkgs";
  };

  outputs =
    {
      self,
      nixpkgs,
      treefmt-nix,
    }:
    let
      systems = [
        "x86_64-linux"
        "aarch64-linux"
      ];
      forAllSystems = f: nixpkgs.lib.genAttrs systems (system: f nixpkgs.legacyPackages.${system});

      mkUmvpn =
        pkgs:
        pkgs.buildGoModule {
          pname = "umvpn";
          version = "0.1.0";

          src = pkgs.lib.cleanSource ./.;

          vendorHash = null;

          meta = {
            description = "Headless CMU VPN authentication for openconnect";
            homepage = "https://codeberg.org/ScottyLabs/umvpn";
            license = pkgs.lib.licenses.bsd3;
            mainProgram = "umvpn";
            platforms = pkgs.lib.platforms.linux;
          };
        };

      treefmtEval = forAllSystems (
        pkgs:
        treefmt-nix.lib.evalModule pkgs {
          programs.gofmt.enable = true;
          programs.nixfmt.enable = true;
        }
      );
    in
    {
      overlays.default = final: _prev: {
        umvpn = mkUmvpn final;
      };

      packages = forAllSystems (pkgs: rec {
        umvpn = mkUmvpn pkgs;
        default = umvpn;
      });

      formatter = forAllSystems (pkgs: treefmtEval.${pkgs.system}.config.build.wrapper);

      checks = forAllSystems (pkgs: {
        formatting = treefmtEval.${pkgs.system}.config.build.check self;
      });
    };
}
