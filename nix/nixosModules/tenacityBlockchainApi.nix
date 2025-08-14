{ moduleWithSystem, ... }:
moduleWithSystem (
  perSystem@{ config, inputs' }:
  nixos@{
    config,
    pkgs,
    lib,
    ...
  }:
  with lib;
  let
    cfg = config.services.tenacityBlockchainApi;
    settingsFormat = pkgs.formats.json { };
    pkgs' = perSystem.config.packages;
    submodule = types.submodule (
      { name, ... }:
      {
        options = {
          backend = mkOption {
            type = types.enum [
              "inprocess"
              "httppeer"
              "fabric"
            ];
            default = "fabric";
          };

          settings = mkOption rec {
            inherit (settingsFormat) type;
            apply = recursiveUpdate default;
            default = {
              host = {
                address = "127.0.0.1";
                port = 8080;
              };

              api = {
                implementation = cfg.instances.${name}.backend;
              };

              logging.level = "info";
            };
          };
        };
      }
    );
  in
  {
    options = {
      services.tenacityBlockchainApi = {
        enable = mkEnableOption (mdDoc "TENACITy Hyperledger Fabric Chaincode REST API");
        instances = mkOption { type = types.attrsOf submodule; };
      };
    };

    config = mkIf cfg.enable {
      systemd.services = mapAttrs' (
        n: v:
        nameValuePair "tenacityBlockchainApi-${n}" {
          description = "Cryptocurrency network monitoring";
          after =
            [ "network-online.target" ]
            ++ lib.lists.optional (v.backend == "hyperledger")
              "fabric-channel-${v.settings.api.hyperledger.channelname}-commit-${v.settings.api.hyperledger.chaincodename}.service";
          wantedBy = [ "multi-user.target" ];
          serviceConfig = {
            ExecStart = "${pkgs'.tenacity-blockchain-api}/bin/${pkgs'.tenacity-blockchain-api.meta.mainProgram} --config ${settingsFormat.generate "config.json" v.settings}";

            User = "fabric";

            Restart = "always";
            RestartSec = "5s";
          };
        }
      ) cfg.instances;
    };
  }
)
