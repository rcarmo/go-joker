(require '[rum.core :as rum])
(require '[rum.core1 :as rum1])

(rum/defc Foo < rum/static [{:keys [bar/foo]}] [:div (str foo)])

(rum/literal-subvec 1)
(rum/literal-subvec [0])
(defn variadic-rest [x & ^Seq xs] x)
(variadic-rest 1)
(rum/tagged-rest 1)
