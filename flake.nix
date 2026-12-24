{
  description = "ohm - decode resistor markings";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable-small";
    flake-utils.url = "github:numtide/flake-utils";
    # nixpkgs has only the free goreleaser, and no coderabbit-cli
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
            builtins.elem (nixpkgs.lib.getName pkg) ["goreleaser-pro" "coderabbit-cli"];
        };
      in {
        formatter = pkgs.alejandra;

        devShells.default = pkgs.mkShell {
          packages = with pkgs; [
            actionlint
            alejandra
            changie
            fd
            gh
            go
            golangci-lint
            gopls
            gotestsum
            gotools # stringer
            govulncheck
            jjui
            jujutsu
            just
            nixd
            pkgs.nur.repos.goreleaser.goreleaser-pro
            pkgs.nur.repos.lmdevv.coderabbit-cli
            python3
            ripgrep
            sd
            shellcheck # actionlint uses it too
            upx
          ];
        };
      }
    );
}
