{
  lib,
  buildGoModule,
  installShellFiles,
}:

buildGoModule {
  pname = "umvpn";
  version = "0.1.0";

  src = lib.cleanSource ../.;

  vendorHash = "sha256-5lq6ZLtOhyio0kEKybnjfvWh9LyrNlC4ifsZMF+XQbg=";

  nativeBuildInputs = [ installShellFiles ];

  postInstall = ''
    installManPage man/*.1 man/*.8
  '';

  meta = {
    description = "Headless CMU VPN authentication for openconnect";
    homepage = "https://codeberg.org/ScottyLabs/umvpn";
    license = lib.licenses.bsd3;
    mainProgram = "umvpn";
    platforms = lib.platforms.linux ++ lib.platforms.darwin;
  };
}
