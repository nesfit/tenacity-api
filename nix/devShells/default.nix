{ inputs', pkgs, ... }:
pkgs.mkShellNoCC {
  packages = with pkgs; [
    go
    gotools
    gotestsum
    gocover-cobertura
    delve
  ];
  shellHook = ''
    export GOTOOLCHAIN=local
  '';
}
