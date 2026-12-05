{
  buildGoApplication,
  globset,
  makeWrapper,
  lib,
  git,
  nix,
  nix-prefetch-git,
  nix-prefetch-github,
}:
let
  root = ../tools/update;
in
buildGoApplication {
  pname = "kubepkgs-update";
  version = "0.1.0";
  subPackages = [ "cmd/kubepkgs-update" ];
  src = lib.fileset.toSource {
    inherit root;
    fileset = globset.lib.globs root [
      "go.mod"
      "go.sum"
      "**/*.go"
      "**/testdata/**"
    ];
  };
  modules = ../tools/update/gomod2nix.toml;
  # subPackages above restricts the default checkPhase to cmd/kubepkgs-update
  # (which has no tests); run the full suite explicitly instead.
  checkPhase = ''
    runHook preCheck
    export GOFLAGS=''${GOFLAGS//-trimpath/}
    go test ./...
    runHook postCheck
  '';
  nativeBuildInputs = [ makeWrapper ];
  postFixup = ''
    wrapProgram $out/bin/kubepkgs-update \
      --prefix PATH : ${
        lib.makeBinPath [
          git
          nix
          # Without it, nix-prefetch-github falls back to <nixpkgs>, which CI lacks.
          nix-prefetch-git
          nix-prefetch-github
        ]
      }
  '';
  meta.mainProgram = "kubepkgs-update";
}
