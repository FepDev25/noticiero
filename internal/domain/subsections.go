package domain

// SubsectionDefaults is installed once, after the existing category and follow catalogs.
type SubsectionDefaults struct {
	Version     string        `json:"version"`
	ParentNames map[ID]string `json:"parentNames"`
	Links       []Category    `json:"links"`
	Categories  []Category    `json:"categories"`
	Sources     []Source      `json:"sources"`
	Assignments []Assignment  `json:"assignments"`
}
