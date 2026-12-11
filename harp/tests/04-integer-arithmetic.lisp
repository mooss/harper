; Arithmetic tests: integer ops and comparison behavior.

;;;;;;;;;;;;;;;;
;; Valid code ;;

; Ints, nesting, line comment and whitespace are ignored.
(+ 1 2 (* 2 3)) ; comment ignored
; => 9

; + * identity on single arg, - unary negation, - / left fold.
(+ (- 10 3 2) (* 2 3) (/ 100 5 2) (+ 5) (* 5) (- 5))
; => 26

; Comparisons: true cases.
(< 1 2)
; => true
(<= 2 2)
; => true
(> 3 2)
; => true
(>= 3 3)
; => true

; Comparisons: false cases.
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

; Division truncates toward zero.
(/ 7 2)
; => 3
(/ -7 2)
; => -3

; + reprs as an opaque builtin function.
+
; => <builtin function>

;;;;;;;;;;;;;;;;;;;;;
;; Expected errors ;;

(+)
; =>err expected at least 1 args, got 0

(/ 1 0)
; =>err division by zero

(+ 1 (/ 1 0) 2)
; =>err division by zero

(/ 1)
; =>err expected at least 2 args, got 1

(< 1 2 3)
; =>err expected 2 args, got 3

(+ 1 "a")
; =>err expected typ.Int, got typ.String (a)
