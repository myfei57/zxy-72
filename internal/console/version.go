package console

const Version = "1.0.0"

type BuildInfo struct {
	Version string
	Name    string
}

func (p *Plant) Build() BuildInfo {
	return BuildInfo{Version: Version, Name: "desalplant"}
}

func (b BuildInfo) Label() string {
	return b.Name + "/" + b.Version
}
