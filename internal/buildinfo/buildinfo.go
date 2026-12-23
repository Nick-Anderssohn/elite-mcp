package buildinfo

// Name is the program and MCP server name.
const Name = "elite-mcp"

// Repository is the address of the project's public repository, with no
// trailing slash. Its path is the owner's account and then the repository.
const Repository = "https://github.com/Nick-Anderssohn/elite-mcp"

// Version is a var so a release build can set it with -ldflags -X.
var Version = "dev"

// UserAgent is the User-Agent header the program sends with every request:
// the name, the version, and the address where whoever runs the service
// called can find the project and write to it.
func UserAgent() string {
	return Name + "/" + Version + " (+" + Repository + ")"
}
