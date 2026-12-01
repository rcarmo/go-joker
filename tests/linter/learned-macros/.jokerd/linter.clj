(ns rum.core)

(defmacro defc [& params]
	(let [[name _ _ arg-vector & body] params]
   `(defn ~name ~arg-vector ~@body)))

(defmacro literal-subvec [idx]
  (subvec [1 2 3] (if (vector? idx) (first idx) idx) 2))

(defmacro tagged-rest [x & ^Seq xs] x)

(ns rum.core1)

(defmacro defc1 [& params]
	(let [[name _ _ arg-vector & body] params]
   `(defn ~name ~arg-vector ~@body)))

(ns rum.core2)

(defmacro defc2 [& params]
	(let [[name _ _ arg-vector & body] params]
   `(defn ~name ~arg-vector ~@body)))


(in-ns 'user)
