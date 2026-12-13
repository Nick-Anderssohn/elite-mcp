// Package mcptest holds test helpers that connect a client to the server,
// in-process or as a child process, on either protocol path.
//
// A test can connect a client session to a server in-process (Connect), or
// start the server as a child process (Start) and talk to it over real stdio,
// either through a client session (Process.Connect) or through a raw JSON-RPC
// connection (Process.ConnectRaw) for requests the SDK's client refuses to
// send. The child is the test binary re-run as the server (ReRun) or a built
// program (Built).
//
// Every connecting helper works on two protocol paths. The client's newest
// revision sends server/discover and never initialize; an older revision sends
// initialize. The server takes different branches for the two, so tests run on
// both, as subtests named "newest" and "older".
//
// It also holds what tests in several packages need to read what a server sent
// back: the text and the decoded answer of a tool result (OnlyText, Answer),
// and the server's log as records (LogBuffer).
//
// A child `Program` marked `Private` never has its stderr printed, and is
// named by its file name alone. `Recorder` is a `testing.TB` that keeps what a
// helper prints, so a test can check it. It is test support: only test files
// import it.
package mcptest
