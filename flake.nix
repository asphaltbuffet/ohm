{
  description = "ohm - calculate resistor values";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable-small";
    flake-utils.url = "github:numtide/flake-utils";
    # nixpkgs has only the free goreleaser
    nur.url = "github:nix-community/NUR";
  };

  outputs = {
    nixpkgs,
    flake-utils,
    nur,
    ...
  }:
    flake-utils.lib.eachDefaultSystem (
      system: let
        pkgs = import nixpkgs {
          inherit system;
          overlays = [nur.overlays.default];
          config.allowUnfreePredicate = pkg:
            builtins.elem (nixpkgs.lib.getName pkg) ["goreleaser-pro"];
        };
      in {
        formatter = pkgs.alejandra;

        devShells.default = pkgs.mkShell {
          packages = with pkgs; [
            go
            gopls
            gotools # stringer
            golangci-lint
            gotestsum
            govulncheck
            just
            changie
            pkgs.nur.repos.goreleaser.goreleaser-pro
            upx
            actionlint
            shellcheck # actionlint uses it too
            alejandra
            jujutsu
            jjui
            gh
            ripgrep
            fd
            sd
            nixd
          ];
        };
      }
    );
}
