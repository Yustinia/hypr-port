package model

type ConfigKey string

const (
	FSConfig    ConfigKey = "_fs_config"
	FileContext ConfigKey = "_file_contexts"
	FSOptions   ConfigKey = "_fs_options"
)

func FSConfigFile(partition string) string {
	return partition + string(FSConfig)
}

func FileContextFile(partition string) string {
	return partition + string(FileContext)
}

func OptionsFile(partition string) string {
	return partition + string(FSOptions)
}
