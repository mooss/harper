; Reader errors defined in rad/reader.go, triggered through Harp syntax.
; Each form below fails in the reader (before evaluation).

; Unexpected closing delimiter: ")" is a close with no matching open.
)
; =>err shape: unexpected closing ")"

; Unbalanced expression: "(" with no matching ")".
(1 2
; =>err shape: unbalanced expression (missing ")")

; Unbalanced through a prefix: quoted list with no closing paren.
'(1 2
; =>err shape: unbalanced expression (missing ")")

; Dangling prefix: "'" with no form after it (reader at EOF).
'
; =>err shape: dangling prefix "'" (missing form)

; Atom error: integer out of machine int range, strconv.ParseInt fails.
99999999999999999999999999
; =>err shape: int: value out of range

; Atom error: invalid string escape, lib.Unquote fails.
"\q"
; =>err shape: invalid escape \q
