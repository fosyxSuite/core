package dbhealth

import "strconv"

// BucketlessItoa maakt van een id tekst (hulp voor tests).
func BucketlessItoa(n int64) string { return strconv.FormatInt(n, 10) }
