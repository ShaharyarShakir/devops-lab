{
  description = "DevOps lab toolchain";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-26.05";

  outputs =
    { nixpkgs, ... }:
    let
      systems = [ "x86_64-linux" "aarch64-linux" ];
      forAll = f: nixpkgs.lib.genAttrs systems (system: f nixpkgs.legacyPackages.${system});
    in
    {
      devShells = forAll (pkgs:
        let
          # Guest kernel built by Firecracker CI.
          # TODO(decision): guest kernel source and updates.
          kernel = pkgs.fetchurl {
            url = "https://s3.amazonaws.com/spec.ccfc.min/firecracker-ci/v1.15/${pkgs.stdenv.hostPlatform.parsed.cpu.name}/vmlinux-6.1.155";
            hash = {
              x86_64-linux = "sha256-4g5G0MNsVcDRAU6yBXYXGz89kiJg2feSAXrv9Trz1PI=";
              aarch64-linux = "sha256-41RLEGA6y/PbSSy1LgANIrogLLS2O5rdAnVlaD4RxZE=";
            }.${pkgs.stdenv.hostPlatform.system};
          };
        in
        {
        compute = pkgs.mkShell {
          packages = [ pkgs.go pkgs.firecracker pkgs.e2fsprogs pkgs.jq pkgs.zip ];
          LAB_VMLINUX = kernel;
        };
        default = pkgs.mkShell {
          packages = [ pkgs.go pkgs.gopls pkgs.podman-compose pkgs.openssh pkgs.opentofu pkgs.awscli2 ];
        };
      });
    };
}
