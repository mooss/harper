; Binding tests: def globals and let locals.

;;;;;;;;;;;;;;;;;;;;;;;;;;;
;; Global bindings (def) ;;

; Bare def reprs as a builtin special form.
def
; => <builtin special form>

; def introduces a global binding and returns the bound value.
(def answer 42)
; => 42

; Defined symbol resolve via env.
(+ answer 8)
; => 50

; Def can redefine a value by referencing its previous one.
(def x 1)
(def x (+ x 10))
x
; => 11

; Can only bind symbols.
(def 123 456)
; =>err expected typ.Symbol, got typ.Int (123)
(def :kw 456)
; =>err expected typ.Symbol, got typ.Keyword (kw)

;;;;;;;;;;;;;;;;;;;;;;;;;;
;; Local bindings (let) ;;

; Bare let reprs as a builtin special form.
let
; => <builtin special form>

; let with temporary bindings.
(let (a 10 b 20) (+ a b))
; => 30

; let with empty bindings evaluates body in child env.
(let () answer)
; => 42

; let nesting, shadowing and sequential visibility (y sees inner x).
(let (x 1) (let (x 2 y (+ x 3)) (+ x y)))
; => 7

; def is visible inside a later let body.
(def base 100)
(let (offset 23) (+ base offset))
; => 123

; let bindings are temporary and disappear once the body exits.
(let (tmp-scope-check 1) tmp-scope-check)
; => 1
tmp-scope-check
; =>err symbol `tmp-scope-check` not found

(let 123 456)
; =>err expected typ.List, got typ.Int (123)

missing-sym-xyz
; =>err symbol `missing-sym-xyz` not found

(let (a 1 b) a)
; The location of this error is not ideal (2:6 would be better) but that's good enough for now.
; =>err@ 2:2 odd-numbered let bindings
