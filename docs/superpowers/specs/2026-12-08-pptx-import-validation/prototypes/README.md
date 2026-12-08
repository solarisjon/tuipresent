Throwaway Python prototypes from the validation round, kept as the reference to port to Go
(`classify.py` holds the fallback predicates and starting thresholds). They are not run by any test,
and `classify.py` imports `extract` from a hardcoded `/tmp/pptx-validate/heuristics` path.
