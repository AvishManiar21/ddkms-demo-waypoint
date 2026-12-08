package geo

// Coord is a WGS84 position stored as a fixed-point integer in units of
// 1e-7 degrees. At the equator one unit is roughly 11 millimetres, which is
// finer than any GPS fix we receive, and integers compare and hash exactly.
type Coord struct {
	LatE7 int32
	LonE7 int32
}

func FromDegrees(lat, lon float64) Coord {
	return Coord{LatE7: int32(lat * 1e7), LonE7: int32(lon * 1e7)}
}

func (c Coord) Degrees() (float64, float64) {
	return float64(c.LatE7) / 1e7, float64(c.LonE7) / 1e7
}
