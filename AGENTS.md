# AGENTS.md

This file is for a coding agent, and for the person it works for.

holos.run is the website of Holos Distributes, Inc. It holds the pages of
the company, and publishes the docs of each Holos source repository at its
latest release.

## Commits

- Sign every commit with GPG and give it a DCO sign-off: `git commit -s -S`.
  A ruleset on `main` refuses an unsigned commit, and the DCO check refuses a
  commit without a `Signed-off-by` trailer.
- Change `main` through a pull request. Merge it with a merge commit or a
  squash, which GitHub signs. Rebase merging is off, since GitHub does not
  sign a rebased commit.
- Write the subject in the imperative, and say why in a wrapped body above
  the `Signed-off-by` trailer.
