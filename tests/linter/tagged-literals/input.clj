;; Should PASS

[{:db/fn #db/fn  {:lang "java"
                  :params [db e doc]
                  :code "return list(list(\":db/add\", e, \":db/doc\", doc))"}}]

#inst "2026-07-10T12:34:56Z"
#uuid "123e4567-e89b-12d3-a456-426614174000"

;; Should FAIL

#t 4
#g [a]
