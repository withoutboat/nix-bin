{
  description = "Custom CLI utilities and daemons for NixOS";

  inputs.nixpkgs.url = "github:nixos/nixpkgs/nixos-unstable";

  outputs = { self, nixpkgs }:
    let
      supportedSystems = [ "x86_64-linux" "aarch64-linux" ];
      forAllSystems = f: nixpkgs.lib.genAttrs supportedSystems (system: f {
        pkgs = import nixpkgs { inherit system; };
      });
    in
    {
      packages = forAllSystems ({ pkgs }:
        let
          go = pkgs.callPackage ./modules/go.nix { };
          rust = pkgs.callPackage ./modules/rust.nix { };
          scripts = pkgs.callPackage ./modules/scripts.nix {
            inherit (go) projector;
          };
        in
        {
          inherit scripts;
        } // go // rust // {
          default = rust.vial-daemon;
        });

      devShells = forAllSystems ({ pkgs }: {
        default = pkgs.mkShell {
          packages = with pkgs; [ cargo rustc clippy rustfmt go gopls ];
        };
      });
    };
}
