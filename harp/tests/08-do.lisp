; Do tests: sequencing and return value.

;;;;;;;;;;;;;;
;; Valid do ;;

(do 1 2 3)
; => 3

(do 1)
; => 1

(do (+ 1 2) (* 3 4) (- 10 3))
; => 7

(do)
; => <void>

; Actions run in order.
(do (def do-x 1) (def do-x (+ do-x 1)) do-x)
; => 2

; Nested dos.
(do (do 1 2) (do 3 4))
; => 4
(do 1 (do 2 3) 4)
; => 4

; Interaction with other forms.
(let (x 10) (do (+ x 1) (+ x 2)))
; => 12
(do (if true 1 2) (if false 1 2))
; => 2
((fun (x) (do x (+ x 1) (+ x 2))) 10)
; => 12

; Bare do reprs as a builtin special form.
do
; => <builtin special form>

;;;;;;;;;;;;;;;;;;;;;
;; Expected errors ;;

(do bad-sym-xyz)
; =>err@ 5:5 symbol `bad-sym-xyz` not found
(do 1 bad-sym-xyz 3)
; =>err@ 1:7 symbol `bad-sym-xyz` not found
(do bad-sym-xyz (/ 1 0))
; =>err@ 1:5 symbol `bad-sym-xyz` not found
(do (/ 1 0) bad-sym-xyz)
; =>err@ 1:6 division by zero
(do 1 2 (+ 1 "a"))
; =>err@ 1:10 expected typ.Int, got typ.String (a)
(do ((fun (x) x) 1 2))
; =>err@ 1:6 expected 1 args, got 2
(do 1 (do 2 bad-sym-xyz) 3)
; =>err@ 1:13 symbol `bad-sym-xyz` not found
