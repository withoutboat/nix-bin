{ pkgs }:

{
  projector = pkgs.buildGoModule {
    pname = "projector";
    version = "0.1.0";
    src = ../go;
    vendorHash = null;
    subPackages = [ "cmd/projector" ];
    meta = with pkgs.lib; {
      description = "CLI tool to synchronize git repositories based on a projects YAML configuration";
      homepage = "https://github.com/withoutboat/nix-bin";
      license = licenses.mit;
      maintainers = [ ];
      mainProgram = "projector";
      platforms = platforms.linux;
    };
  };
}
