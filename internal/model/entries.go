package model

func CloneEntries(entries []Entry) []Entry {
	cloned := make([]Entry, len(entries))
	copy(cloned, entries)
	return cloned
}

func RemoveEntry(entries []Entry, id string) ([]Entry, Entry, bool) {
	for i := range entries {
		if entries[i].ID != id {
			continue
		}
		removed := entries[i]
		entries = append(entries[:i], entries[i+1:]...)
		return entries, removed, true
	}
	return entries, Entry{}, false
}
