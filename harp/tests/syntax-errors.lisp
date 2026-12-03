; Lexical errors: tokenizer rejects bad starts, unterminated strings and bad boundaries.

;;;;;;;;;;;;;;;;;;;;;;;;;
;; Invalid token start ;;

#
; =>err@ 6:1 syntax: invalid token start at `#`

#oops
; =>err@ 2:1 syntax: invalid token start at `#`

(a # b)
; =>err@ 2:4 syntax: invalid token start at `#`

,
; =>err@ 2:1 syntax: invalid token start at `,`

[
; =>err@ 2:1 syntax: invalid token start at `[`

]
; =>err@ 2:1 syntax: invalid token start at `]`

{a}
; =>err@ 2:1 syntax: invalid token start at `{`

`
; =>err@ 2:1 syntax: invalid token start at "`"

\
; =>err@ 2:1 syntax: invalid token start at `\`

|
; =>err@ 2:1 syntax: invalid token start at `|`

é
; =>err@ 2:1 syntax: invalid token start at `é`

;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;
;; Unbalanced double quotes ;;

"abc
; =>err@ 5:1 syntax: unbalanced double quote at `"abc`

"
; =>err@ 2:1 syntax: unbalanced double quote at `"`

"abc\
; =>err@ 2:1 syntax: unbalanced double quote at `"abc\`

;;;;;;;;;;;;;;;;;;;;;;;;;;;;
;; Invalid token boundary ;;

123abc
; It would be cool if the syntax error pointed at the exact character, not at the beginning of the
; token.
; Would probably require defining a separate error type.
; =>err@ 5:1 syntax: invalid token boundary at `123a`: 'a' is not a boundary character

12x
; =>err@ 2:1 syntax: invalid token boundary at `12x`: 'x' is not a boundary character

123"a"
; =>err@ 2:1 syntax: invalid token boundary at `123"`: '"' is not a boundary character

123'a
; =>err@ 2:1 syntax: invalid token boundary at `123'`: '\'' is not a boundary character

foo"bar"
; =>err@ 2:1 syntax: invalid token boundary at `foo"`: '"' is not a boundary character

foo'bar
; =>err@ 2:1 syntax: invalid token boundary at `foo'`: '\'' is not a boundary character

;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;
;; Less trivial error locations ;;

(foo bar # baz)
; =>err@ 5:10 syntax: invalid token start at `#`

(foo bar
  # baz)
; =>err@ 3:3 syntax: invalid token start at `#`

   ,
; =>err@ 2:4 syntax: invalid token start at `,`

(foo 12x)
; =>err@ 2:6 syntax: invalid token boundary at `12x`: 'x' is not a boundary character

(foo
  123abc)
; =>err@ 3:3 syntax: invalid token boundary at `123a`: 'a' is not a boundary character
