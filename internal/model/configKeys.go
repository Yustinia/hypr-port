package model

var ConfigKeys = struct {
	FS      string
	File    string
	Options string
}{
	FS:      "_fs_config",
	File:    "_file_contexts",
	Options: "_fs_options",
}

func FSConfigFile(partition string) string {
	return partition + ConfigKeys.FS
}

func FileContextFile(partition string) string {
	return partition + ConfigKeys.File
}

func OptionsFile(partition string) string {
	return partition + ConfigKeys.Options
}
