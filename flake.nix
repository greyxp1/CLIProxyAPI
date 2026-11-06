{
  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

  outputs = {
    self,
    nixpkgs,
  }: let
    forAllSystems = nixpkgs.lib.genAttrs ["x86_64-linux" "aarch64-linux"];
  in {
    packages = forAllSystems (system: {
      default = nixpkgs.legacyPackages.${system}.buildGoModule {
        pname = "cliproxyapi";
        version = "pool-${self.shortRev or "dirty"}";
        src = self;
        vendorHash = "sha256-2p7WK+LTk/9Kb1XW5gVMP9ZC+otSLOtWXT39DBgA/fY=";
        # The pool database uses SQLite through cgo.
        env.CGO_ENABLED = 1;
        # The prompt log searches with SQLite FTS5.
        tags = ["sqlite_fts5"];
        subPackages = ["cmd/server"];
        ldflags = ["-s" "-w" "-X main.Version=pool-${self.shortRev or "dirty"}"];
        postInstall = "mv $out/bin/server $out/bin/cliproxyapi";
        meta = {
          description = "CLIProxyAPI with a shared Claude, Codex and Antigravity subscription pool";
          license = nixpkgs.lib.licenses.mit;
          mainProgram = "cliproxyapi";
        };
      };
    });
  };
}
