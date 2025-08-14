{ self', pkgs, ... }:
{
  program = pkgs.writeShellApplication {
    name = "tenacity-blockchain-generate-spec";
    runtimeInputs = [
      pkgs.curl
      self'.packages.tenacity-blockchain-api
    ];
    text = ''
      tenacity-blockchain-api &
      API_PID=$!

      sleep 1

      curl http://localhost:8080/docs/openapi.json -o api/openapi.json

      kill $API_PID
    '';
  };
}
