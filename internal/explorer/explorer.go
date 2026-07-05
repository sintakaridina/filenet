package explorer

// ActiveFolder returns the path of the active file manager window, or fallback Downloads.
func ActiveFolder() (string, bool) {
	if path, ok := activeFolderPlatform(); ok && path != "" {
		return path, true
	}
	return downloadsFolder(), false
}
