# Harp tests

This folder contains the Harp test suite.
Tests are written as ordinary Harp source files (`.lisp`) that pair each form with an expectation comment.

The files are roughly ordered by how primitive the features tested are, with later tests reusing features tested in previous files.

## Writing tests

Each test file is made of one or more line of code followed by one expectation comment.
Expectation comments describe the expected result of the previous form and can take three different shapes:
 - `; => <value>`: the form must evaluate to `<value>` (its printed representation).
 - `; =>err <message>` - the form must fail with an error whose message is exactly `<message>`.
 - `; =>err@ <line>:<col> <message>` - same, but the error must also be reported at the given line and column.
   Lines start at 1 after the previous expectation comment and columns also start at 1.

Example:
```lisp
(+ 1 2)
; => 3

(/ 1 0)
; =>err division by zero
```
