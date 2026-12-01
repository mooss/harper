; Core literals, arithmetic, comparisons and bindings in few dense cases.

; Ints, nesting, line comment and whitespace are ignored.
(+ 1 2 (* 2 3)) ; comment ignored
; => 9

; + * identity on single arg, - unary negation, - / left fold.
(+ (- 10 3 2) (* 2 3) (/ 100 5 2) (+ 5) (* 5) (- 5))
; => 26

; Strings self-evaluate, \n \" \\ round-trip through Quote/Unquote.
"a\nb\"c\\d"
; => "a\nb\"c\\d"

; Empty string.
""
; => ""

; Bools and keywords self-evaluate.
true
; => true
false
; => false
:kw
; => :kw

; Comparisons: all true cases.
(< 1 2)
; => true
(<= 2 2)
; => true
(> 3 2)
; => true
(>= 3 3)
; => true

; Comparisons: all false cases.
(< 2 1)
; => false
(<= 3 2)
; => false
(> 1 2)
; => false
(>= 2 3)
; => false

; Signed ints.
(+ -5 10 -3)
; => 2

; def introduces binding and returns value.
(def answer 42)
; => 42

; Symbols resolve via env (uses previous def).
(+ answer 8)
; => 50

; let with temporary bindings.
(let (a 10 b 20) (+ a b))
; => 30

; let with empty bindings evaluates body in child env.
(let () answer)
; => 42

; let nesting, shadowing and sequential visibility (y sees inner x).
(let (x 1) (let (x 2 y (+ x 3)) (+ x y)))
; => 7

; Bare builtins/specials repr as opaque values.
+
; => <builtin function>
def
; => <internal special form>

;;;;;;;;;;;;;;;;;;;;;
;; Expected errors ;;

(+)
; =>err expected at least 1 args, got 0

(/ 1 0)
; =>err division by zero

(/ 1)
; =>err expected at least 2 args, got 1

(< 1 2 3)
; =>err expected 2 args, got 3

()
; =>err cannot evaluate the empty list

(1 2)
; =>err expected callable, got typ.Int (1)

(+ 1 "a")
; =>err expected typ.Int, got typ.String (a)

(def 123 456)
; =>err expected typ.Symbol, got typ.Int (123)

(let (a 1 b) a)
; =>err odd-numbered let bindings

(let 123 456)
; =>err expected typ.List, got typ.Int (123)

missing-sym-xyz
; =>err symbol `missing-sym-xyz` not found

"\q"
; =>err reader: invalid escape \q
