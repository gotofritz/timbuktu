# What the repository already had on GitHub, adopted into Terraform's state by
# the first apply. After that, these blocks do nothing and can go.

import {
  to = module.timbuktu.github_repository.this
  id = "timbuktu"
}

import {
  to = module.timbuktu.github_branch_default.this
  id = "timbuktu"
}
