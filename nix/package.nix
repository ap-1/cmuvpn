{
  lib,
  buildGoModule,
}:

buildGoModule {
  pname = "umvpn";
  version = "0.1.0";

  src = lib.cleanSource ../.;

  vendorHash = null;

  meta = {
    description = "Headless CMU VPN authentication for openconnect";
    homepage = "https://codeberg.org/ScottyLabs/umvpn";
    license = lib.licenses.bsd3;
    mainProgram = "umvpn";
    platforms = lib.platforms.linux;
  };
}
