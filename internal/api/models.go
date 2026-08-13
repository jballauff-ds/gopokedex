package api

type NamedLink struct {
	URL  *string	`json:"url"`
	Name string		`json:"name"`
}

type NamedResultsPage struct {
	Previous *string 			`json:"previous"`
	Next     *string      `json:"next"`
	Count    int         	`json:"count"`
	Results  []NamedLink	`json:"results"`
}

type EncounterMethodRate struct {
	EncounterMethod	NamedLink `json:"encounter_method"`
	VersionDetails	[]struct {
		Rate		int				`json:"rate"`
		Version NamedLink `json:"version"`
	}	`json:"version_details"`
}

type LanguageName struct {
	Name     string 		`json:"name"`
	Language NamedLink	`json:"language"`
}

type EncounterDetail struct {
	MinLevel        int       	`json:"min_level"`
	MaxLevel        int       	`json:"max_level"`
	Chance          int       	`json:"chance"`
	Method          NamedLink		`json:"method"`
	ConditionValues []NamedLink	`json:"condition_values"`
	PokemonDetails 	interface{} `json:"pokemon_details"`
}

type PokemonEncounter struct {
	Pokemon					NamedLink 			`json:"pokemon"`
	VersionDetails	[]struct {
		MaxChance					int 							`json:"max_chance"`
		Version 					NamedLink 				`json:"version"`
		EncounterDetails	[]EncounterDetail `json:"encounter_details"`
	}`json:"version_details"`
}

type LocationArea struct {
	ID                   	int    									`json:"id"`
	Name                 	string 									`json:"name"`
	GameIndex            	int    									`json:"game_index"`
	Location							NamedLink 							`json:"location"`
	EncounterMethodRates	[]EncounterMethodRate 	`json:"encounter_method_rates"`
	Names									[]LanguageName 					`json:"names"`
	PokemonEncounters 		[]PokemonEncounter 			`json:"pokemon_encounters"`
}

type Ability struct {
	IsHidden bool 			`json:"is_hidden"`
	Slot     int  			`json:"slot"`
	Ability  *NamedLink	`json:"ability"`
}

type PastAbility struct {
	Generation 	NamedLink `json:"generation"`
	Abilities		[]Ability `json:"abilities"`
}

type GameIndex struct {
	GameIndex int 		`json:"game_index"`
	Version NamedLink `json:"version"`
}

type HeldItem struct {
	Item NamedLink `json:"item"`
	VersionDetails []struct {
		Rarity  int 			`json:"rarity"`
		Version NamedLink `json:"version"`
	} `json:"version_details"`
}

type Move struct {
	Move NamedLink `json:"move"`
	VersionGroupDetails []struct {
		LevelLearnedAt 	int 			`json:"level_learned_at"`
		Order 					int 			`json:"order"`
		VersionGroup 		NamedLink	`json:"version_group"`
		MoveLearnMethod NamedLink `json:"move_learn_method"`
	}	`json:"version_group_details"`
}

type Sprite struct { 
	BackDefault      *string  `json:"back_default"`
	BackFemale       *string	`json:"back_female"`
	BackShiny        *string	`json:"back_shiny"`
	BackShinyFemale  *string	`json:"back_shiny_female"`
	FrontDefault     *string 	`json:"front_default"`
	FrontFemale      *string 	`json:"front_female"`
	FrontShiny       *string 	`json:"front_shiny"`
	FrontShinyFemale *string 	`json:"front_shiny_female"`
}

type Cries struct {
	Latest *string `json:"latest"`
	Legacy *string `json:"legacy"`
}

type Stat struct {
	BaseStat int 				`json:"base_stat"`
	Effort   int 				`json:"effort"`
	Stat     NamedLink	`json:"stat"`
}

type Type struct {
	Slot int 				`json:"slot"`
	Type NamedLink	`json:"type"`
}

type PastType struct {
	Generation	NamedLink `json:"generation"`
	Types 			[]Type 		`json:"types"`
}

type Pokemon struct {
	IsDefault      					bool					`json:"is_default"`
	ID             					int						`json:"id"`
	BaseExperience 					int						`json:"base_experience"`
	Height         					int						`json:"height"`
	Order          					int						`json:"order"`
	Weight         					int						`json:"weight"`
	Name           					string				`json:"name"`
	LocationAreaEncounters	string				`json:"location_area_encounters"`
	Sprites 								Sprite			 	`json:"sprites"`
	Cries 									Cries					`json:"cries"`
	Species 								NamedLink 		`json:"species"`
	Abilities      					[]Ability 		`json:"abilities"`
	Forms 									[]NamedLink		`json:"forms"`
	GameIndices 						[]GameIndex 	`json:"game_indices"`
	HeldItems 							[]HeldItem 		`json:"held_items"`
	Moves										[]Move 				`json:"moves"`
	Stats 									[]Stat 				`json:"stats"`
	Types 									[]Type 				`json:"types"`
	PastTypes 							[]PastType 		`json:"past_types"`
	PastAbilities 					[]PastAbility	`json:"past_abilities"`
}
