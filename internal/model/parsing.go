package model

type Config struct {
	Version   int              `toml:version`
	Device    Device           `toml:device`
	Packages  Packages         `toml:packages`
	Move      Move             `toml:move`
	Copy      Copy             `toml:copy`
	BuildProp []BuildPropEntry `toml:build_prop`
}

type Device struct {
	Host string `toml:host`
	Port string `toml:port`
}

type Packages struct {
	Remove []string `toml:remove`
}

type Move struct {
	Items []FileOperation `toml:items`
}

type Copy struct {
	Items []FileOperation `toml:items`
}

type FileOperation struct {
	From      string `toml:from`
	To        string `toml:to`
	Overwrite string `toml:overwrite`
}

type BuildPropEntry struct {
	Target    string   `toml:target`
	Partition string   `toml:partition`
	Lines     []string `toml:lines`
}
