{ pkgs, projector }:

let
  scriptFiles = builtins.attrNames (pkgs.lib.filterAttrs
    (name: type: type == "regular" && pkgs.lib.hasSuffix ".sh" name)
    (builtins.readDir ../scripts));
in
pkgs.symlinkJoin {
  name = "nix-bin-scripts";
  paths = map (file: pkgs.writeShellApplication {
    name = pkgs.lib.removeSuffix ".sh" file;
    runtimeInputs = [ pkgs.nix ]
      ++ pkgs.lib.optionals (file == "nix-sync.sh") [ projector pkgs.git ];
    text = builtins.readFile (../scripts + "/${file}");
  }) scriptFiles;
}
