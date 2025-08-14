{
  inputs = {
    flake-parts.url = "github:hercules-ci/flake-parts";
    haumea.url = "github:nix-community/haumea/v0.2.2";
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-24.11";
    treefmt-nix.url = "github:numtide/treefmt-nix";
  };

  outputs =
    { self, ... }@inputs:
    let
      lib = inputs.nixpkgs.lib;
      h = inputs.haumea.lib;
    in
    inputs.flake-parts.lib.mkFlake { inherit inputs; } (
      { config, moduleWithSystem, ... }:
      {
        imports = [ inputs.treefmt-nix.flakeModule ];

        systems = [
          "x86_64-linux"
          "aarch64-darwin"
          "aarch64-linux"
        ];

        flake = {
          nixosModules = h.load {
            src = ./nix/nixosModules;
            loader = h.loaders.default;
            inputs = {
              inherit moduleWithSystem;
            };
          };
        };

        perSystem =
          {
            self',
            inputs',
            pkgs,
            system,
            ...
          }:
          {
            apps = h.load {
              src = ./nix/apps;
              inputs = {
                inherit self' inputs' pkgs;
              };
            };

            packages = h.load {
              src = ./nix/pkgs;
              inputs = {
                inherit self' inputs' pkgs;
              };
            };

            devShells = h.load {
              src = ./nix/devShells;
              inputs = {
                inherit self' inputs' pkgs;
              };
            };

            treefmt = {
              projectRootFile = "flake.nix";
              programs = {
                nixfmt-rfc-style.enable = true;
                gofmt.enable = true;
              };
              settings = {
                global.excludes = [ "vendor/*" ];
              };
            };
          };
      }
    );
}
