# Waypoint design notes

## Coordinate representation

Positions are stored as fixed-point integers in units of 1e-7 degrees, not as
floating-point degrees. One unit is about 11 millimetres at the equator, finer
than any fix our devices produce. Integers compare and hash exactly, which
matters because we deduplicate stops by position and use positions as map keys.

## Units

Every distance in the service is metres and every duration is seconds, both as
integers. No function takes a unit argument. Conversion to whatever a user's
locale displays happens once, in the presentation layer.

## Route history

A completed route is written once and never updated. Recalculating a route
produces a new row rather than mutating the old one, so the plan a driver was
given at 6am remains retrievable after the plan is revised at 9am.
