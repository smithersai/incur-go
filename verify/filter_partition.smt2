; Run z3 verify/filter_partition.smt2. Expect four sat/unsat pairs.
; Each context has a witness before the counterexample search.
; FuzzSlicePartition, FuzzSliceRelativeBounds and FuzzSliceComposition
; exercise the corresponding operations on the actual Go slices.
(set-logic QF_LIA)
(declare-const n Int)
(declare-const i Int)
(declare-const start Int)
(declare-const end Int)
(assert (>= n 0))
(define-fun min2 ((x Int) (y Int)) Int (ite (< x y) x y))
(define-fun max2 ((x Int) (y Int)) Int (ite (> x y) x y))
(define-fun bound ((size Int) (x Int)) Int
 (max2 0 (min2 size (ite (< x 0) (+ size x) x))))
(define-fun contains ((size Int) (a Int) (b Int) (k Int)) Bool
 (and (<= (bound size a) k) (< k (bound size b))))

; A split at an arbitrary signed pivot assigns each source index to
; exactly one side. No index outside the source belongs to either side.
(push)
(check-sat)
(define-fun left () Bool (contains n 0 start i))
(define-fun right () Bool (contains n start n i))
(assert (or (and left right)
            (xor (or left right) (and (<= 0 i) (< i n)))))
(check-sat)
(pop)

; Replace negative endpoints by absolute positions, saturating at zero.
(push)
(assert (and (< start 0) (< end 0)))
(check-sat)
(assert (xor (contains n start end i)
             (contains n (max2 0 (+ n start)) (max2 0 (+ n end)) i)))
(check-sat)
(pop)

; Translate a second nonnegative window into a single interval in
; the original sequence. Include reversed and empty windows.
(push)
(declare-const a Int)
(declare-const b Int)
(assert (and (>= a 0) (>= b 0)))
(define-fun base () Int (bound n start))
(define-fun width () Int (max2 0 (- (bound n end) base)))
(define-fun flat ((x Int)) Int (+ base (min2 width x)))
(check-sat)
(assert (xor (and (contains n start end i) (contains width a b (- i base)))
             (contains n (flat a) (flat b) i)))
(check-sat)
(pop)

; For either Go int width, computing size + a negative offset and
; subtracting normalized bounds both fit in a signed int.
(push)
(declare-const limit Int)
(assert (or (= limit 2147483647) (= limit 9223372036854775807)))
(assert (and (<= n limit) (<= (- (- limit) 1) start) (< start 0)))
(define-fun fits ((x Int)) Bool (and (<= (- (- limit) 1) x) (<= x limit)))
(check-sat)
(assert (not (and (fits (+ n start)) (fits (- (bound n end) (bound n start))))))
(check-sat)
(pop)
