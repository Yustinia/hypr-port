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

var PartitionFormat = struct {
	EXT4  string
	EROFS string
}{
	EXT4:  "ext4",
	EROFS: "erofs",
}
