package test

// ReturnVarParamNames has parameters named after the r0, r1, ... variables
// that the testify template declares to hold return values.
type ReturnVarParamNames interface {
	Lerp(r0, r1, t float64) float64
	Swap(r0, r1 string) (string, string)
	Check(r1 int) (bool, error)
}
