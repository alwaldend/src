{
  description = "Reusable Nix components and miscellaneous images";

  outputs = { self }: {
    nixosModules.asus_zenbook_a14_ux3407na = import ./modules/asus_zenbook_a14_ux3407na;
    packages = { };
  };
}
