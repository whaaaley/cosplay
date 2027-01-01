;; The engine. It runs every program of the words that docs/file.md names, and the program is data in its memory, as that page lays it out.
;; It has no import and no global, and no instruction here writes to the memory: it can reach nothing, and it keeps nothing between two calls.
;; What came back is one number: 0 when it worked, 1 NotFound, 2 Refused, 4 SignedOut, 8 AlreadyDone, 16 Failed, and 32 when nobody knows.
(module
  (memory (export "memory") 1)

  ;; Whether a button or a switch is there. `at` is where its right stands: the fields that have to be open to change, and whether the row has to be open to removal.
  (func (export "stands") (param $at i32) (param $edit i32) (param $remove i32) (result i32)
    (i32.and
      ;; No field is asked for that isn't open.
      (i32.eqz (i32.and (i32.load (local.get $at)) (i32.xor (local.get $edit) (i32.const -1))))
      (i32.le_u (i32.load (i32.add (local.get $at) (i32.const 4))) (local.get $remove))))

  ;; What stands at a list, or at one thing that was loaded, which counts as one row: 0 that it loads, 1 what it says, 2 that it is empty, 3 its rows.
  (func (export "listed") (param $has_come i32) (param $came i32) (param $rows i32) (result i32)
    (if (i32.eqz (local.get $has_come)) (then (return (i32.const 0))))
    (if (local.get $came) (then (return (i32.const 1))))
    (select (i32.const 3) (i32.const 2) (local.get $rows)))

  ;; What follows a press: 0 nothing, 1 to say what is wrong, 2 to send, 3 to open, 4 to go.
  ;; `does` is 0 to send, 1 to open and 2 to go, as in the file.
  (func (export "pressed") (param $does i32) (param $is_busy i32) (param $fits i32) (result i32)
    (if (local.get $is_busy) (then (return (i32.const 0))))
    (if (i32.eqz (local.get $fits)) (then (return (i32.const 1))))
    (i32.add (local.get $does) (i32.const 2)))

  ;; What follows a reply. `at` is where the way of the procedure stands, 0 for load and 1 for act, with its answers behind it. `is_here` says whether the visit that sent it is still on the screen.
  ;; Gives what is said, as a number of the kind above, and what follows: 1 to close and go on, 2 to ask again for all that was loaded, 4 to offer the same once more.
  (func (export "came") (param $at i32) (param $came i32) (param $is_here i32) (result i32 i32)
    (local $is_act i32)
    (local.set $is_act (i32.load (local.get $at)))
    ;; An answer that the contract doesn't name is none.
    (if (i32.and (local.get $came) (i32.const 15))
      (then
        (if (i32.eqz (i32.and (local.get $came) (i32.load (i32.add (local.get $at) (i32.const 4)))))
          (then (local.set $came (i32.const 32))))))
    (if (i32.eqz (local.get $is_act))
      (then
        ;; Nothing is written by a load, so it has failed. One of an earlier visit is dropped.
        (if (i32.eqz (local.get $is_here)) (then (return (i32.const 0) (i32.const 0))))
        (return (select (i32.const 16) (local.get $came) (i32.and (local.get $came) (i32.const 56))) (i32.const 0))))
    ;; It is done, now or by an earlier try.
    (if (i32.eqz (i32.and (local.get $came) (i32.const 55)))
      (then (return (i32.const 0) (select (i32.const 3) (i32.const 2) (local.get $is_here)))))
    ;; Somebody who is no longer here hears nothing, but what may be stored has to be seen.
    (if (i32.eqz (local.get $is_here))
      (then (return (i32.const 0) (select (i32.const 2) (i32.const 0) (i32.eq (local.get $came) (i32.const 32))))))
    (if (i32.eq (local.get $came) (i32.const 1)) (then (return (i32.const 1) (i32.const 2))))
    (local.get $came)
    ;; When nobody knows, it may be stored, so what is there has to be seen too.
    (select (i32.const 6) (i32.const 0) (i32.eq (local.get $came) (i32.const 32)))))
