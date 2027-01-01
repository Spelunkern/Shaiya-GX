package skilltiming

import "time"

// ReleaseHold is how long after a prepared skill releases before the next skill
// may start, the same for every skill and body.
const ReleaseHold = 750 * time.Millisecond
