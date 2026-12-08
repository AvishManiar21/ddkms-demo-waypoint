# Waypoint

Delivery route planning. Given a depot, a set of stops and a fleet, Waypoint
produces a route per vehicle that respects delivery time windows and vehicle
capacity.

    go run ./cmd/waypoint

Requires PostgreSQL with PostGIS on `DATABASE_URL`.
