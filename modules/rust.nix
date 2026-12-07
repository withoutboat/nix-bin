{ pkgs }:

{
  vial-daemon = pkgs.rustPlatform.buildRustPackage {
    pname = "vial-daemon";
    version = "0.1.0";
    src = ../rust;
    cargoLock.lockFile = ../rust/Cargo.lock;
    meta = with pkgs.lib; {
      description = "Lightweight background daemon for tracking active keyboard layer on W-Corne DH747";
      homepage = "https://github.com/withoutboat/nix-bin";
      license = licenses.mit;
      maintainers = [ ];
      mainProgram = "vial-daemon";
      platforms = platforms.linux;
    };
  };
}
