{
  description = "Reusable Nix components and miscellaneous images";

  inputs.nixpkgs.url = "tarball+https://releases.nixos.org/nixos/26.11/nixos-26.11.4395.32495c760d5d/nixexprs.tar.xz";

  outputs = { self, nixpkgs }:
    let
      zenbook = import ./modules/asus_zenbook_a14_ux3407na {
        pkgs = nixpkgs.legacyPackages.aarch64-linux;
      };
      live = nixpkgs.lib.nixosSystem {
        system = "aarch64-linux";
        modules = [ zenbook ./images/asus_zenbook_a14_ux3407na ];
      };
    in
    {
      nixosModules.asus_zenbook_a14_ux3407na = zenbook;

      checks.aarch64-linux.asus_zenbook_a14_ux3407na = import ./modules/asus_zenbook_a14_ux3407na/test.nix {
        inherit nixpkgs zenbook;
      };
      checks.x86_64-linux.asus_zenbook_a14_ux3407na_iso = import ./images/asus_zenbook_a14_ux3407na/test.nix {
        pkgs = nixpkgs.legacyPackages.x86_64-linux;
        iso = self.packages.x86_64-linux.asus_zenbook_a14_ux3407na_iso;
      };

      packages = nixpkgs.lib.genAttrs [ "x86_64-linux" "aarch64-linux" ] (system:
        let
          buildPkgs = nixpkgs.legacyPackages.${system};
          asus = import ./modules/asus_zenbook_a14_ux3407na/bsp.nix buildPkgs;
        in
        {
          asus_zenbook_a14_ux3407na_bios = asus.bios;
          asus_zenbook_a14_ux3407na_iso = import ./images/asus_zenbook_a14_ux3407na/make-iso.nix {
            inherit buildPkgs;
            inherit (live) config;
          };
        }
      );
    };
}
