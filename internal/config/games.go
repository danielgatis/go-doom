package config

// GameInfo contains metadata about a DOOM game
type GameInfo struct {
	ID          string
	Name        string
	Description string
	WADFile     string
}

// Games contains all available games
var Games = []GameInfo{
	{
		ID:          "doom1",
		Name:        "Doom Shareware",
		Description: "The original shareware release",
		WADFile:     "doom1.wad",
	},
	{
		ID:          "doom",
		Name:        "Doom Registered",
		Description: "The full registered version",
		WADFile:     "doom.wad",
	},
	{
		ID:          "doomu",
		Name:        "Ultimate Doom",
		Description: "Doom with a fourth episode",
		WADFile:     "doomu.wad",
	},
	{
		ID:          "doom2",
		Name:        "Doom II: Hell on Earth",
		Description: "The sequel with 32 levels",
		WADFile:     "doom2.wad",
	},
	{
		ID:          "plutonia",
		Name:        "Final Doom: The Plutonia Experiment",
		Description: "Challenging megawad by the Casali brothers",
		WADFile:     "plutonia.wad",
	},
	{
		ID:          "tnt",
		Name:        "Final Doom: TNT Evilution",
		Description: "32-level megawad by TeamTNT",
		WADFile:     "tnt.wad",
	},
}

// GameByID returns the game info for the given ID
func GameByID(id string) *GameInfo {
	for i := range Games {
		if Games[i].ID == id {
			return &Games[i]
		}
	}
	return nil
}

// DefaultGame returns the default game (doom1)
func DefaultGame() *GameInfo {
	return &Games[0]
}
