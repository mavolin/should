{ pkgs, ... }: {
  languages.go = {
    enable = true;
    enableHardeningWorkaround = true;
  };
  languages.nix.enable = true;

  packages = with pkgs; [ goreleaser ];

  tasks = {
    "coverage:report".exec = "go test -coverprofile=coverage.out ./...";
  };

  git-hooks.hooks = {
    # keep-sorted start block=yes
    action-validator.enable = true;
    actionlint.enable = true;
    golangci-lint.enable = true;
    gotest.enable = true;
    keep-sorted.enable = true;
    mixed-line-endings.enable = true;
    nixfmt.enable = true;
    trim-trailing-whitespace.enable = true;
    # keep-sorted end
  };
}
