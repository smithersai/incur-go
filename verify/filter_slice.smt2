; Run z3 verify/filter_slice.smt2. Expect sat, unsat, unsat.
; Mathematical model of jsSlice (filter.go). FuzzFilterSlice checks
; production Go against the same independent membership specification.
(set-logic QF_LIA)
(declare-const size Int)
(declare-const start Int)
(declare-const end Int)
(declare-const i Int)
(assert (>= size 0))
; Only negative bounds are added to the nonnegative size, so the sum
; remains between those operands even at Go's signed integer limits.
(define-fun offset ((x Int)) Int (ite (< x 0) (+ size x) x))
(define-fun clamp ((x Int)) Int (ite (< x 0) 0 (ite (> x size) size x)))
(define-fun lo () Int (clamp (offset start)))
(define-fun upper () Int (clamp (offset end)))
(define-fun hi () Int (ite (< upper lo) lo upper))
(check-sat)
(push)
(assert (not (and (<= 0 lo) (<= lo hi) (<= hi size))))
(check-sat)
(pop)
; An index compared to a negative bound is counted from the right.
(define-fun relative ((x Int)) Int (ite (< x 0) (- i size) i))
(define-fun selected () Bool
 (and (<= 0 i) (< i size) (<= start (relative start)) (< (relative end) end)))
(assert (xor selected (and (<= lo i) (< i hi))))
(check-sat)
