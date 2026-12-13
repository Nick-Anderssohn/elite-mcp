// Package upstream is the polite HTTP JSON caller: User-Agent, pacing between
// request starts, per-attempt timeout, one retry, response size cap, typed
// errors.
//
// It sends one User-Agent and nothing that identifies the user or the PC,
// keeps request starts apart, gives each attempt a timeout, retries once when
// that can help, caps the size of a response, and reports each kind of failure
// as its own type.
//
// Every wait goes through its `Clock`, so tests never wait real seconds. Knows
// nothing about any one data source.
//
// The adapters build URLs and bodies and decode into their own types.
package upstream
