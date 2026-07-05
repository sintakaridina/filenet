package clipboard

// Reader reads file paths from the system clipboard.
type Reader interface {
	FilePaths() ([]string, error)
}

func New() Reader {
	return newPlatformReader()
}
