package hslabs

// #include <stdlib.h>
// #include <hslabs.h>
import "C"

import "unsafe"

// Tables are the game's tables a plan reads: the Yellow Star sectors a scan can reveal, planet types, building types
// and planet upgrades.
type Tables struct {
	YellowStarSectors []SectorRow     // in table order
	PlanetTypes       []PlanetType    // in table order
	BuildingTypes     []BuildingType  // in table order
	PlanetUpgrades    []PlanetUpgrade // by level, from 0
	RedStarScanner    string          // the Red Star scanner's building type
	HydrogenUnit      int             // a unit of hydrogen in the game's fixed point
}

// SectorRow is a row of the Yellow Star sector table: what a scan can reveal. A scan reveals a fixed row (Weight of
// 100 or more) first, in table order, else one of the unused rows at the lowest MinScannerLevel with any unused.
type SectorRow struct {
	Index           int // its row of the table
	Name            string
	Weight          int
	MinScannerLevel int
	BlueStarAnomaly bool
	PlanetTypes     []string
	Moons           int // in all
	AsteroidsMax    int
	HydrogenPerDay  int
	Bases           int     // Cerberus bases
	BaseModel       *string // its bases' model; nil for none
}

// PlanetType is a planet type.
type PlanetType struct {
	Name          string
	ColonizeCost  int
	Models        []string
	CreditStorage []int // the credit storage a planet of the type gives at each upgrade level, from 0
}

// BuildingType is a building type.
type BuildingType struct {
	Name             string
	Levels           int
	SeparatePerLevel bool            // each one built is a level higher
	ByLevel          []BuildingLevel // from 0
}

// BuildingLevel is a level of a building type; -1 for a value its tables do not give at that level.
type BuildingLevel struct {
	Cost, BuildSeconds, RedStarLevel int
	ScanCost, ScanSeconds            int // for a scanner
}

// PlanetUpgrade is a level of planet upgrade.
type PlanetUpgrade struct {
	Cost, Seconds int
	RedStarLevel  int // the Red Star level it needs, 0 for none
}

// BuildingQuote is what buying a building of a type costs in the client's star now, as the game's buy command works
// it out.
type BuildingQuote struct {
	Similar int // the player's buildings of the type in the star
	Cost    int
	Seconds int
}

func cText(read func(*C.char, C.int) C.int) (string, bool) {
	var text [64]C.char
	if read(&text[0], C.int(len(text))) != 0 {
		return "", false
	}
	return C.GoString(&text[0]), true
}

func readTables(view *C.hslabs_tables_view) *Tables {
	var info C.hslabs_tables
	C.hslabs_tables_info(view, &info)
	tables := &Tables{RedStarScanner: C.GoString(&info.red_star_scanner[0]), HydrogenUnit: int(info.hydrogen_unit)}
	for i := C.int(0); i < info.sector_row_count; i++ {
		var r C.hslabs_sector_row
		if C.hslabs_tables_sector_row(view, i, &r) != 0 {
			continue
		}
		row := SectorRow{
			Index: int(r.index), Name: C.GoString(&r.name[0]), Weight: int(r.weight),
			MinScannerLevel: int(r.min_scanner_level), BlueStarAnomaly: r.blue_star_anomaly != 0, Moons: int(r.moons),
			AsteroidsMax: int(r.asteroids_max), HydrogenPerDay: int(r.hydrogen_per_day), Bases: int(r.bases),
		}
		if r.has_base_model != 0 {
			model := C.GoString(&r.base_model[0])
			row.BaseModel = &model
		}
		for j := C.int(0); j < r.planet_type_count; j++ {
			if name, ok := cText(func(text *C.char, n C.int) C.int {
				return C.hslabs_tables_sector_row_planet_type(view, i, j, text, n)
			}); ok {
				row.PlanetTypes = append(row.PlanetTypes, name)
			}
		}
		tables.YellowStarSectors = append(tables.YellowStarSectors, row)
	}
	for i := C.int(0); i < info.planet_type_count; i++ {
		var p C.hslabs_planet_type
		if C.hslabs_tables_planet_type(view, i, &p) != 0 {
			continue
		}
		planet := PlanetType{Name: C.GoString(&p.name[0]), ColonizeCost: int(p.colonize_cost)}
		for j := C.int(0); j < p.model_count; j++ {
			if model, ok := cText(func(text *C.char, n C.int) C.int {
				return C.hslabs_tables_planet_type_model(view, i, j, text, n)
			}); ok {
				planet.Models = append(planet.Models, model)
			}
		}
		for j := C.int(0); j < p.storage_count; j++ {
			var storage C.int
			if C.hslabs_tables_planet_type_storage(view, i, j, &storage) == 0 {
				planet.CreditStorage = append(planet.CreditStorage, int(storage))
			}
		}
		tables.PlanetTypes = append(tables.PlanetTypes, planet)
	}
	for i := C.int(0); i < info.building_type_count; i++ {
		var b C.hslabs_building_type
		if C.hslabs_tables_building_type(view, i, &b) != 0 {
			continue
		}
		building := BuildingType{
			Name: C.GoString(&b.name[0]), Levels: int(b.levels), SeparatePerLevel: b.separate_per_level != 0,
		}
		for j := C.int(0); j < b.level_count; j++ {
			var l C.hslabs_building_level
			if C.hslabs_tables_building_level(view, i, j, &l) == 0 {
				building.ByLevel = append(building.ByLevel, BuildingLevel{
					Cost: int(l.cost), BuildSeconds: int(l.build_seconds), RedStarLevel: int(l.red_star_level),
					ScanCost: int(l.scan_cost), ScanSeconds: int(l.scan_seconds),
				})
			}
		}
		tables.BuildingTypes = append(tables.BuildingTypes, building)
	}
	for i := C.int(0); i < info.planet_upgrade_count; i++ {
		var u C.hslabs_planet_upgrade
		if C.hslabs_tables_planet_upgrade(view, i, &u) == 0 {
			tables.PlanetUpgrades = append(tables.PlanetUpgrades, PlanetUpgrade{
				Cost: int(u.cost), Seconds: int(u.seconds), RedStarLevel: int(u.red_star_level),
			})
		}
	}
	return tables
}

// ReadTables reads the game's tables a plan reads. They need no star.
func (c *Client) ReadTables() (*Tables, error) {
	if c.c == nil {
		return nil, ErrClosed
	}
	var tables *Tables
	var r C.hslabs_result
	run(func() {
		var view *C.hslabs_tables_view
		r = C.hslabs_read_tables(c.c, &view)
		if r != C.HSLABS_OK {
			return
		}
		defer C.hslabs_free_tables(view)
		tables = readTables(view)
	})
	if err := errorOf(result(r), "", ""); err != nil {
		return nil, err
	}
	return tables, nil
}

// QuoteBuilding gives what buying a building of the type (a building type's name, such as "Scanner") costs in the
// client's star now. It returns ErrNoStar when the client is in no star, and a *RefusedError for no such
// type.
func (c *Client) QuoteBuilding(buildingType string) (*BuildingQuote, error) {
	if c.c == nil {
		return nil, ErrClosed
	}
	name := C.CString(buildingType)
	defer C.free(unsafe.Pointer(name))
	var q C.hslabs_building_quote
	var r C.hslabs_result
	run(func() { r = C.hslabs_quote_building(c.c, name, &q) })
	if err := errorOf(result(r), "no such building type", ""); err != nil {
		return nil, err
	}
	return &BuildingQuote{Similar: int(q.similar), Cost: int(q.cost), Seconds: int(q.seconds)}, nil
}
