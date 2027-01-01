package model

var HostPartitions = []string{
	"mi_ext",
	"odm",
	"vendor",
	"product",
	"system_ext",
}

var PortPartitions = []string{
	"product",
	"system_ext",
	"system",
	"mi_ext",
}

const (
	EXT4  string = "ext4"
	EROFS string = "erofs"
)
