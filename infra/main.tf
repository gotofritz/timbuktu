# This repository's settings, as they were on GitHub when frip wrote this file.
# ./modules/repository has the rules every repository shares, and the default of
# each argument left out here.

module "timbuktu" {
  source = "./modules/repository"

  name        = "timbuktu"
  description = "A local knowledge based system based around a RAG"

  has_projects = true

  # The checks a pull request waits for, by job name. Rename a job here too, or
  # a pull request waits for a check that never reports.
  required_checks = [
    "Build & Test (macos-latest)",
    "Build & Test (ubuntu-latest)",
    "Build & Test (windows-latest)",
    "Cross-compile darwin/amd64",
    "Cross-compile darwin/arm64",
    "Cross-compile linux/amd64",
    "Cross-compile linux/arm64",
    "Cross-compile windows/amd64",
    "Cross-compile windows/arm64",
    "Lint",
    "Test Coverage",
    "Vulnerability scan",
  ]
}
