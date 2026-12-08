package route

// Metres is the single distance unit used throughout the service. Nothing in
// this package accepts or returns miles, kilometres or feet; conversion
// happens only at the presentation edge.
type Metres int64

// Seconds is the single duration unit for travel time.
type Seconds int64

func (m Metres) Kilometres() float64 { return float64(m) / 1000 }
