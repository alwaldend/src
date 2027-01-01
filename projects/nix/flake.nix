{
  description = "Reusable Nix components and miscellaneous images";

  inputs.nixpkgs.url = "tarball+https://releases.nixos.org/nixos/26.11/nixos-26.11.4395.32495c760d5d/nixexprs.tar.xz";

  outputs = { self, nixpkgs }: {
    nixosModules.asus_zenbook_a14_ux3407na = import ./modules/asus_zenbook_a14_ux3407na {
      pkgs = nixpkgs.legacyPackages.aarch64-linux;
    };
    checks.aarch64-linux.asus_zenbook_a14_ux3407na = import ./modules/asus_zenbook_a14_ux3407na/test.nix {
      inherit nixpkgs;
      zenbook = self.nixosModules.asus_zenbook_a14_ux3407na;
    };
    packages = nixpkgs.lib.genAttrs [ "x86_64-linux" "aarch64-linux" ] (system:
      let
        pkgs = nixpkgs.legacyPackages.${system};
        asus = import ./modules/asus_zenbook_a14_ux3407na/bsp.nix pkgs;
      in
      {
        asus_zenbook_a14_ux3407na_bios = asus.bios;
      }
    );
  };
}
