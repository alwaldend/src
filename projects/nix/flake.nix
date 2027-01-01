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
    packages = { };
  };
}
