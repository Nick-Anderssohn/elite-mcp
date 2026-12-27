// Package upstream is the polite HTTP JSON caller: User-Agent, pacing between
// request starts, per-attempt timeout, one retry, response size cap, typed
// errors. It also sends a form, once.
//
// It sends one User-Agent and nothing that identifies the user or the PC,
// keeps request starts apart, gives each attempt a timeout, retries a JSON
// request once when that can help, caps the size of a response, and reports
// each kind of failure as its own type.
//
// Every wait goes through its `Clock`, so tests never wait real seconds. Knows
// nothing about any one data source.
//
// A form is a request that must not be made twice, such as one that starts a
// job, so `PostForm` sends it once: no retry, and no redirect followed. It
// takes its turn and carries the User-Agent as every other request does. A
// failed one leaves the question whether the server may already be working on
// it. `MayHaveTaken` answers that from the error, and says no only when that is
// certain: the request never left (`NetworkError.NeverLeft`), or was refused
// with a 4xx.
//
// The adapters build URLs and bodies and decode into their own types.
package upstream
