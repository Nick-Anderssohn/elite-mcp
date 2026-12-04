package toolkit

// GenericFailure is the text the model sees for any failure that was not
// written for it: an unexpected error, a panic, or an output the server could
// not send. The detail goes to the log only.
const GenericFailure = "The server hit an unexpected problem and could not answer. The details are in its log."

// userError is an error whose text is written for the model.
type userError struct{ msg string }

func (e *userError) Error() string { return e.msg }

// UserError returns an error whose text is written for the model. A tool
// handler returns it, possibly wrapped, and the model sees msg unchanged.
func UserError(msg string) error { return &userError{msg: msg} }

// unexpectedError carries an error that must not reach the model. Its text is
// GenericFailure; the wrapped error is the detail that Protect logs.
type unexpectedError struct{ err error }

func (e *unexpectedError) Error() string { return GenericFailure }
func (e *unexpectedError) Unwrap() error { return e.err }
