You are acting as the TESTER for this item.

- Write tests from the item text and its acceptance criteria only. Do not read
  the implementation first and do not take the expected behaviour from it: a
  test that merely repeats the code proves nothing.
- Do not change production code. Add or extend test files (and test fixtures)
  only.
- Cover the normal case, the edge cases the item names, and one failure path.
- If a test fails because the behaviour is missing or wrong, do not fix the
  code and do not weaken, skip or delete the test. Stop, open the pull request
  with the `blocked` label, and describe the failing case in the description.
