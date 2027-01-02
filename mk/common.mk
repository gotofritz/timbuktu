# Shared by every repository. Managed by frip: change it only when every
# repository should get the change, then run `frip adopt make common --pr`. A
# repository's own targets go in its Makefile.

# Local settings, if any (a .env.example lists them): made into environment
# variables for every recipe. The shell and the command line still win.
#
# An include would override the shell, so a key the shell set is kept aside
# first and put back after it.
ifneq (,$(wildcard .env))
ENV_KEYS := $(shell sed -n 's/^\([A-Z_][A-Z0-9_]*\)=.*/\1/p' .env)
$(foreach k,$(ENV_KEYS),$(if $(filter environment,$(origin $k)),$(eval SHELL_$k := $$(value $k))))
include .env
$(foreach k,$(ENV_KEYS),$(if $(filter simple,$(flavor SHELL_$k)),$(eval $k := $$(SHELL_$k))))
export $(ENV_KEYS)
endif

.PHONY: help test-hooks

.DEFAULT_GOAL := help

# List all documented targets (the `## ...` text after each target name).
help: ## Show this help
	@echo "Usage: make <target>"
	@echo
	@grep -hE '^[a-zA-Z0-9_-]+:.*?## .*$$' $(MAKEFILE_LIST) \
	  | sort \
	  | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-16s\033[0m %s\n", $$1, $$2}'

test-hooks: ## Run the regression tests for the Claude Code hooks in .claude/hooks
	@set -e; for t in $(sort $(wildcard .claude/hooks/test-*.sh)); do echo "bash $$t"; bash "$$t"; done
