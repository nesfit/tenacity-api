{ self', pkgs, ... }:
with pkgs;
let
  tenacityApi = self'.packages.tenacity-blockchain-api;
in
pkgs.dockerTools.buildLayeredImage {
  name = tenacityApi.pname;
  tag = "latest";
  created = "now";
  contents = [
    (buildEnv {
      name = "image-root";
      paths = [
        bashInteractive
        coreutils
        tenacityApi
      ];
      pathsToLink = [
        "/bin"
        "/etc"
        "/var"
      ];
    })
  ];
  extraCommands = ''
    mkdir -m 0777 -p tmp
  '';
  maxLayers = 10;
  config = {
    Cmd = [ tenacityApi.meta.mainProgram ];
    ExposedPorts = {
      "8080/tcp" = { };
    };
  };
}
