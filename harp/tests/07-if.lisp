; If tests: truthiness, branching and laziness.

;;;;;;;;;;;;;;;
;; Valid ifs ;;

; false is the only falsy value, everything else is truthy.
(if true 1 2)
; => 1
(if false 1 2)
; => 2
(if 0 1 2)
; => 1
(if "" 1 2)
; => 1
(if :kw 1 2)
; => 1

; cond is evaluated, else is optional (missing else with false cond yields void).
(if (< 1 2) 10 20)
; => 10
(if (< 2 1) 10 20)
; => 20
(if true 1)
; => 1
(let (x (if false 1)) 5)
; => 5

; Untaken branches are never evaluated.
(if true 1 (1 2))
; => 1
(if true 1 bad-sym-xyz)
; => 1
(if false bad-sym-xyz 2)
; => 2

; Nested ifs.
(if true (if false 1 2) 3)
; => 2
(if false 1 (if true 2 3))
; => 2

; Bare if reprs as a builtin special form.
if
; => <builtin special form>

;;;;;;;;;;;;;;;;;;;;;
;; Expected errors ;;

(if)
; =>err@ 5:2 expected 2 or 3 args, got 0

(if true)
; =>err@ 2:2 expected 2 or 3 args, got 1

(if true 1 2 3)
; =>err@ 2:2 expected 2 or 3 args, got 4

; Errors unrelated to if, but occurring inside its branches.
(if false 1 (/ 1 0))
; =>err@ 3:14 division by zero
(if true ((fun (x) x) 1 2) 3)
; =>err@ 1:11 expected 1 args, got 2
(if false 1 (+ 1 "a"))
; Ideally the error would be at column 18.
;TODO: move typ.Unpack to lib or core and use it in fun.Fold and others.
; =>err@ 1:14 expected typ.Int, got typ.String (a)
(if bad-sym-xyz 1 2)
; =>err@ 1:5 symbol `bad-sym-xyz` not found
(if true bad-sym-xyz 2)
; =>err@ 1:10 symbol `bad-sym-xyz` not found
(if false 1 bad-sym-xyz)
; =>err@ 1:13 symbol `bad-sym-xyz` not found
(if true (+ 1 bad-sym-xyz) 2)
; =>err@ 1:15 symbol `bad-sym-xyz` not found
(if true (if false 2 bad-sym-xyz) 3)
; =>err@ 1:22 symbol `bad-sym-xyz` not found
