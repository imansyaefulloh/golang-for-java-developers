package main

import "time"

// shopZone is the time in Bandung, seven hours before UTC. There is no summer time.
var shopZone = time.FixedZone("WIB", 7*60*60)

// late says whether a parcel should have arrived. A normal parcel arrives on the
// third day after it was sent, and an express parcel on the next day.
func (p shipment) late(now time.Time) bool {
	days := 3
	if p.Express {
		days = 1
	}
	year, month, day := p.Created.In(shopZone).Date()
	end := time.Date(year, month, day+days+1, 0, 0, 0, 0, shopZone) // the midnight after the last day
	return p.Status != "delivered" && !now.Before(end)
}
