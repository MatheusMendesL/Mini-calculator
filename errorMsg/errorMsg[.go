package errorMsg

type CalcError struct {
	Msg string
}

func (c CalcError) Error() string { return c.Msg }
