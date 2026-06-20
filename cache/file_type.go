package cache

type FileType string

const (
	FileTypeUnknown     FileType = "unknown"
	FileTypeExtractable FileType = "extractable"
	FileTypeOther       FileType = "other"
)

func (ft FileType) ShouldTryExtract() bool {
	return ft == FileTypeExtractable || ft == FileTypeUnknown
}
