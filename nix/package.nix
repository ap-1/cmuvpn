{
  lib,
  buildGoModule,
  installShellFiles,
}:

buildGoModule {
  pname = "cmuvpn";
  version = "0.1.0";

  src = lib.cleanSource ../.;

  vendorHash = "sha256-UYG+ZCHxczlt5/pZPWq4rM1vlmhEyFYx3bPzHUENvQ4=";

  nativeBuildInputs = [ installShellFiles ];

  postInstall = ''
    installManPage man/*.1 man/*.8
  '';

  meta = {
    description = "Headless sign-in to CMU VPN and Google Workspace";
    homepage = "https://github.com/ap-1/cmuvpn";
    license = lib.licenses.bsd3;
    mainProgram = "cmuvpn";
    platforms = lib.platforms.linux ++ lib.platforms.darwin;
  };
}
