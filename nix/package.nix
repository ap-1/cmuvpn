{
  lib,
  buildGoModule,
}:

buildGoModule {
  pname = "umvpn";
  version = "0.1.0";

  src = lib.cleanSource ../.;

  vendorHash = "sha256-5lq6ZLtOhyio0kEKybnjfvWh9LyrNlC4ifsZMF+XQbg=";

  meta = {
    description = "Headless CMU VPN authentication for openconnect";
    homepage = "https://codeberg.org/ScottyLabs/umvpn";
    license = lib.licenses.bsd3;
    mainProgram = "umvpn";
    platforms = lib.platforms.linux ++ lib.platforms.darwin;
  };
}
