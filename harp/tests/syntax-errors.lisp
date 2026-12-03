; Lexical errors: tokenizer rejects bad starts, unterminated strings and bad boundaries.

;;;;;;;;;;;;;;;;;;;;;;;;;
;; Invalid token start ;;

#
; =>err@ 6:1 syntax: invalid token start at `#`

#oops
; =>err syntax: invalid token start at `#`

(a # b)
; =>err syntax: invalid token start at `#`

,
; =>err syntax: invalid token start at `,`

[
; =>err syntax: invalid token start at `[`

]
; =>err syntax: invalid token start at `]`

{a}
; =>err syntax: invalid token start at `{`

`
; =>err syntax: invalid token start at "`"

\
; =>err syntax: invalid token start at `\`

|
; =>err syntax: invalid token start at `|`

é
; =>err syntax: invalid token start at `é`

;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;
;; Unbalanced double quotes ;;

"abc
; =>err syntax: unbalanced double quote at `"abc`

"
; =>err syntax: unbalanced double quote at `"`

"abc\
; =>err syntax: unbalanced double quote at `"abc\`

;;;;;;;;;;;;;;;;;;;;;;;;;;;;
;; Invalid token boundary ;;

123abc
; =>err syntax: invalid token boundary at `123a`: 'a' is not a boundary character

12x
; =>err syntax: invalid token boundary at `12x`: 'x' is not a boundary character

123"a"
; =>err syntax: invalid token boundary at `123"`: '"' is not a boundary character

123'a
; =>err syntax: invalid token boundary at `123'`: '\'' is not a boundary character

foo"bar"
; =>err syntax: invalid token boundary at `foo"`: '"' is not a boundary character

foo'bar
; =>err syntax: invalid token boundary at `foo'`: '\'' is not a boundary character
