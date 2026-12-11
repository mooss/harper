; Function tests: fun definition, closures and rest args.

;;;;;;;;;;;;;;;;;;;;;;;;;;;;;
;; Basic fixed-arity calls ;;

((fun () 42))
; => 42
((fun (x) x) 7)
; => 7
((fun (x y) (+ x y)) 3 4)
; => 7
((fun (a b c) (- a b c)) 10 3 2)
; => 5
(let (f (fun (x y) (* x y))) (f 6 7))
; => 42
(let (f (fun (x) (+ x 1))
      g (fun (x) (* x 2)))
  (+ (f 3) (g 4)))
; => 12

;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;;
;; Closures and lexical capture ;;

(let (x 10
      f (fun (y) (+ x y)))
  (f 5))
; => 15
(let (x 1)
  (let (f (fun (x) (+ x 100)))
    (f 2)))
; => 102
(let (x 5
      f (fun (x) (+ x 1)))
  (f 10))
; => 11
(let (m (fun (n) (fun (x) (+ n x))))
  ((m 10) 5))
; => 15
(let (c (fun (a) (fun (b) (+ a b))))
  (let (add5 (c 5))
    (add5 7)))
; => 12
(let (f (fun (tmp) (+ tmp 1)))
  (f 5))
; => 6

;;;;;;;;;;;;;;;;;;;;;;;;;;
;; Variadic & rest args ;;

(let (f (fun (a & r) a))
  (f 1 2 3))
; => 1
((fun (a & rest) rest) 1 2 3)
; => (2 3)
((fun (a b & rest) rest) 1 2)
; => ()
((fun (a b & rest) rest) 1 2 3 4)
; => (3 4)
((fun (& rest) rest) 1 2 3)
; => (1 2 3)
((fun (& rest) rest))
; => ()
(let (f (fun (x & r) r)) (f 1))
; => ()
(let (f (fun (x & r) (+ x 1)))
  (f 5 6 7))
; => 6
(let (f (fun (& r) r))
  (f 9 8))
; => (9 8)

;;;;;;;;;;;;;;;;;;;
;; No param leak ;;

; Params don't leak to outer scope.
tmp
; =>err symbol `tmp` not found
r
; =>err symbol `r` not found

;;;;;;;;;;;;;;;;;;;;;
;; Expected errors ;;

((fun (x y) (+ x y)) 1)
; =>err expected 2 args, got 1
((fun (x) x) 1 2)
; =>err expected 1 args, got 2
((fun () 1) 1)
; =>err expected 0 args, got 1
((fun (a & r) a))
; =>err expected at least 1 args, got 0
((fun (a b & r) a) 1)
; =>err expected at least 2 args, got 1
(fun 123 456)
; =>err expected typ.List, got typ.Int (123)
(fun (1 2) 3)
; =>err expected typ.Symbol, got typ.Int (1)
(fun (a 1) a)
; =>err expected typ.Symbol, got typ.Int (1)
(fun (a b &) 1)
; =>err invalid `&` in fun params, should be just before the last symbol
(fun (&) 1)
; =>err invalid `&` in fun params, should be just before the last symbol
(fun (a & b c) 1)
; =>err invalid `&` in fun params, should be just before the last symbol
(fun (& a b) 1)
; =>err invalid `&` in fun params, should be just before the last symbol
(fun (a & 2) a)
; =>err expected typ.Symbol, got typ.Int (2)
(fun (x) 1 2)
; =>err expected 2 args, got 3
(fun (x))
; =>err expected 2 args, got 1
((fun (x) (+ x bad-sym-xyz)) 1)
; =>err@ 1:16 symbol `bad-sym-xyz` not found
((fun (x) bad-sym-xyz) 1)
; =>err@ 1:11 symbol `bad-sym-xyz` not found
((fun (x) (+ x 1)) "a")
; =>err expected typ.Int, got typ.String (a)
