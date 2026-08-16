package model

func CloneEntries(entries []Entry) []Entry {
	cloned := make([]Entry, len(entries))
	copy(cloned, entries)
	return cloned
}

func RemoveEntry(entries []Entry, id string) ([]Entry, Entry, bool) {
	cloned := CloneEntries(entries)
	for i := range cloned {
		if cloned[i].ID != id {
			continue
		}
		removed := cloned[i]
		cloned = append(cloned[:i], cloned[i+1:]...)
		return cloned, removed, true
	}
	return entries, Entry{}, false
}
