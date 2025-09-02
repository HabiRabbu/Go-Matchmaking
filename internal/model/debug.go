package model

type SeedIn struct {
	Count     int      `json:"count"`
	MMRMin    int      `json:"mmr_min"`
	MMRMax    int      `json:"mmr_max"`
	PingMin   int      `json:"ping_min"`
	PingMax   int      `json:"ping_max"`
	Platforms []string `json:"platforms"`
}

type SeedToggleIn struct {
	IntervalMS  int      `json:"interval_ms"`
	Batch       int      `json:"batch"`
	UseExisting bool     `json:"use_existing"`
	CreateNew   bool     `json:"create_new"`
	MMRMin      int      `json:"mmr_min"`
	MMRMax      int      `json:"mmr_max"`
	PingMin     int      `json:"ping_min"`
	PingMax     int      `json:"ping_max"`
	Platforms   []string `json:"platforms"`
}
