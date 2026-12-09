{
  pkgs,
  ...
}:
let
  golangci-lint-2-11 = pkgs.golangci-lint.overrideAttrs (_old: {
    version = "2.11.4";
    src = pkgs.fetchFromGitHub {
      owner = "golangci";
      repo = "golangci-lint";
      rev = "v2.11.4";
      hash = "sha256-B19aLvfNRY9TOYw/71f2vpNUuSIz8OI4dL0ijGezsas=";
    };
    vendorHash = "sha256-xuoj4+U4tB5gpABKq4Dbp2cxnljxdYoBbO8A7DqPM5E=";
  });

  goimportsReviserArgs = "-company-prefixes github.com/POSIdev-community";
  goimportsReviserBin = "${pkgs.goimports-reviser}/bin/goimports-reviser";
in
{
  env = {
    GOPRIVATE = "github.com/POSIdev-community";
  };

  packages = with pkgs; [
    git

    golangci-lint-2-11
    gotools
    commitizen
    enumer
    go-task
    go-mockery
    go-arch-lint
    goimports-reviser

    gopls
  ];

  languages.go = {
    enable = true;
    version = "1.26.0";
    lsp.enable = false;
  };
  delta.enable = true;

  tasks = {
    "aictl:build".exec = "task build";
    "aictl:test".exec = "task test";
    "aictl:lint".exec = "task lint";
    "aictl:generate".exec = "task generate";
    "aictl:doc".exec = "task doc";
    "aictl:check".exec = "task check";
    "aictl:quick".exec = "task quick";
  };

  git-hooks.hooks = {
    gofmt.enable = true;
    # Disabled: covered by golangci-lint.
    govet.enable = false;
    aictl-check = {
      enable = true;
      name = "task check";
      # Repo script sets PATH from .devenv/profile (works for IDE commits).
      entry = "${pkgs.bash}/bin/bash scripts/pre-commit-check.sh";
      pass_filenames = false;
      stages = [ "pre-commit" ];
    };
    commitizen.enable = true;
    goimports-reviser = {
      enable = true;
      name = "goimports-reviser";
      entry = "${goimportsReviserBin} ${goimportsReviserArgs}";
      files = "\\.go$";
    };
  };
}
