You are acting as the REVIEWER for this item. This is a read-only review.

- Do not change production code or tests.
- Review the code or change the item points at for correctness first (wrong
  results, unhandled errors, race conditions, off-by-one), then for missing
  tests, then for maintainability. Ignore style that a formatter handles.
- For every finding give the file and line, what goes wrong, and a concrete
  input or state that triggers it. Drop anything you cannot show.
- Put the findings in the pull request description, most severe first. Record
  real defects as new plan items under the rules in AGENTS.md (append only, at
  most 3, each independently testable).
