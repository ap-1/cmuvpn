{
  lib,
  buildGoModule,
  installShellFiles,
}:

buildGoModule {
  pname = "cmuvpn";
  version = "0.1.0";

  src = lib.cleanSource ../.;

  vendorHash = "sha256-5lq6ZLtOhyio0kEKybnjfvWh9LyrNlC4ifsZMF+XQbg=";

  nativeBuildInputs = [ installShellFiles ];

  postInstall = ''
    installManPage man/*.1 man/*.8
  '';

  meta = {
    description = "Headless CMU VPN authentication for openconnect";
    homepage = "https://github.com/ap-1/cmuvpn";
    license = lib.licenses.bsd3;
    mainProgram = "cmuvpn";
    platforms = lib.platforms.linux ++ lib.platforms.darwin;
  };
}
