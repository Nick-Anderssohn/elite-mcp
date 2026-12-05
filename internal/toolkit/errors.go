package toolkit

// GenericFailure is the text the model sees for any failure that was not
// written for it: an unexpected error, a panic, or an output the server could
// not send. The detail goes to the log only.
const GenericFailure = "The server hit an unexpected problem and could not answer. The details are in its log."

// userError is an error whose text is written for the model. cause, when set,
// is a detail for the server's log that the model does not see.
type userError struct {
	msg   string
	cause error
}

func (e *userError) Error() string { return e.msg }

// UserError returns an error whose text is written for the model. A tool
// handler returns it, possibly wrapped, and the model sees msg unchanged.
// Nothing about it is logged beyond the call's outcome, because msg may
// repeat an argument.
func UserError(msg string) error { return &userError{msg: msg} }

// UserErrorWithCause is UserError for a failure the server's owner needs to
// hear about: the model sees msg unchanged, and Protect writes cause's text
// into the call's one log line, at warn level. The caller chooses what cause
// holds, so it can keep argument values out of the log. A nil cause is the
// same as UserError(msg).
func UserErrorWithCause(msg string, cause error) error {
	return &userError{msg: msg, cause: cause}
}

// unexpectedError carries an error that must not reach the model. Its text is
// GenericFailure; the wrapped error is the detail that Protect logs.
type unexpectedError struct{ err error }

func (e *unexpectedError) Error() string { return GenericFailure }
func (e *unexpectedError) Unwrap() error { return e.err }
