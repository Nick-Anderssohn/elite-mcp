// Package spanshtest is the replay server that stands in for Spansh in every
// test. Serves a set of recorded files by request path and body, fails the
// test on a request body, JSON or a form, that differs from its golden file,
// ignores timestamp values when comparing JSON, can re-base response
// timestamps for tests on the real clock, and serves non-200 statuses and
// series of answers. It is the only source of HTTP answers for test files
// whose package may not import `net/http`. It is test support: only test files
// import it.
//
// It is the one stand-in for Spansh at every test level, and the only source
// of HTTP answers for the test files of spansh, app and cmd/elite-mcp: those
// may not import net/http, so they cannot run a server of their own. Every
// answer they need, every error status included, comes from here. For the
// same reason it tells a test what those files cannot see for themselves: how
// many requests came, to which path, and the User-Agent each one carried
// (Server.Requests, Server.RequestsTo, Server.UserAgents).
//
// # Sets
//
// A server serves one set of recorded files, given as an fs.FS. At its root
// the set holds a manifest, ManifestName, which says when the set was recorded
// and which answers go with which requests:
//
//	{
//	  "recorded_at": "2026-12-04T21:10:00Z",
//	  "routes": [
//	    {"method": "GET", "path": "/api/search/systems", "query": "q=Sol",
//	     "answers": [{"file": "responses/systems_sol.json"}]},
//	    {"method": "POST", "path": "/api/stations/search",
//	     "body": "requests/raw_trader.json",
//	     "answers": [{"file": "responses/raw_trader.json"}]},
//	    {"method": "GET", "path": "/api/stations/field_values/type",
//	     "answers": [{"status": 503}, {"file": "responses/types.json"}]}
//	  ]
//	}
//
// A request that sends a form names its golden file under "form" in place of
// "body". That file is JSON too, one object with a string for each field, so it
// reads as the other golden files do:
//
//	{"method": "POST", "path": "/api/generic/route",
//	 "form": "requests/routes/example.json",
//	 "answers": [{"status": 202, "file": "responses/route_starts/queued.json"}]}
//
// Such a request matches when it holds exactly the fields of the file, each
// with the same text, in any order. A form and a JSON body never match each
// other.
//
// See Route for how a request is matched and how a series of answers is
// served. A test can add or replace a route with Server.Handle, for example to
// give a request a made-up 429 that Spansh has never been seen to send.
//
// A request that matches no route fails the test. When routes exist for its
// method, path and query but its body equals none of their golden files, the
// failure shows the body next to each golden. Either way the server answers it
// with 404 and no body.
//
// # Timestamps
//
// A timestamp value is a JSON string value that is wholly an RFC 3339 time,
// such as "2026-12-04T15:08:17Z", which is how Spansh writes every one.
//
// In requests, every timestamp value is replaced by TimestampPlaceholder
// before the comparison, so a request built on today's date matches a golden
// file recorded on another day.
//
// In responses, the mode decides. AsRecorded serves every file unchanged, for
// tests that run on a fixed clock set to RecordedAt. Rebased moves every
// timestamp value forward by the time passed between RecordedAt and now, for
// tests that run on the real clock, so a row recorded two hours before the
// recording is served as two hours old. A recorded value without a fraction of
// a second is served without one, rounded down. Nothing else in a response
// changes: ids and numbers keep their exact text.
//
// Options.Earlier serves a set as if it had been recorded that much earlier:
// RecordedAt and every response timestamp move back together. In Rebased mode
// that gives the same times as the set itself, which is how a test proves it
// does not depend on the age of its fixtures.
package spanshtest
