package support

// Abilities tells an Inertia page which actions the user may take on a record,
// so it can hide the buttons they can't use. Handlers still authorize each action.
type Abilities struct {
	Update bool `json:"update"`
	Delete bool `json:"delete"`
}
