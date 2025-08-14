{ pkgs, ... }:
let
  fs = pkgs.lib.fileset;
  sourceFiles = fs.unions [
    ../../cmd
    ../../internal
    ../../go.mod
    ../../go.sum
    ../../vendor
  ];
in
pkgs.buildGoModule rec {
  pname = "tenacity-blockchain-api";
  version = pkgs.lib.strings.fileContents ../../version;

  src = fs.toSource {
    root = ../..;
    fileset = sourceFiles;
  };
  vendorHash = null;

  ldflags = [ "-X main.version=${version}" ];

  meta.mainProgram = pname;
}
