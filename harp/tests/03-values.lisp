; Value tests: self-evaluating literals and invalid calls.

;;;;;;;;;;;;;;;;;;;;;;;;;;;;
;; Self-evaluating values ;;

true
; => true
false
; => false
:kw
; => :kw
void
; => <void>
42
; => 42
""
; => ""
"4 8 15 16"
; => "4 8 15 16"

; Newlines, quotes and backslash round-trip through quote/unquote.
"a\nb\"c\\d"
; => "a\nb\"c\\d"

; Strings with spaces and punctuation round-trip unchanged.
"hello, world!"
; => "hello, world!"

; Keywords may contain digits.
:kw2
; => :kw2

;;;;;;;;;;;;;;;;;;;;;;;;;
;; Invalid evaluations ;;

()
; =>err cannot evaluate the empty list

(1 2)
; =>err expected callable, got typ.Int (1)
