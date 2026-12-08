{
  description = "Headless sign-in to CMU VPN and Google Workspace";

  outputs =
    { self, ... }@args:
    let
      inputs = (import ./.tack) {
        overrides = args.tackOverrides or { };
        flakeInputs = args;
      };
      inherit (inputs) nixpkgs treefmt-nix;

      systems = [
        "x86_64-linux"
        "aarch64-linux"
        "aarch64-darwin"
      ];
      forAllSystems = f: nixpkgs.lib.genAttrs systems (system: f nixpkgs.legacyPackages.${system});

      treefmt =
        pkgs:
        treefmt-nix.lib.evalModule pkgs {
          programs.gofmt.enable = true;
          programs.nixfmt.enable = true;
        };
    in
    {
      overlays.default = final: _prev: {
        cmuvpn = final.callPackage ./nix/package.nix { };
      };

      nixosModules.default = ./nix/module.nix;

      packages = forAllSystems (pkgs: rec {
        cmuvpn = pkgs.callPackage ./nix/package.nix { };
        default = cmuvpn;
      });

      formatter = forAllSystems (pkgs: (treefmt pkgs).config.build.wrapper);

      checks = forAllSystems (pkgs: {
        formatting = (treefmt pkgs).config.build.check self;
      });
    };
}
