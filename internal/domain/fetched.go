package domain

// Fetched is what the fetcher brought back for one URL. Err is set, and the other
// fields are empty, when the request failed before a response arrived.
type Fetched struct {
	URL         string
	Status      int
	ContentType string
	Header      map[string]string // lower-cased names; only the ones checks read
	Body        []byte
	Err         string
}

// OK reports whether the response is a 2xx.
func (f Fetched) OK() bool {
	return f.Err == "" && f.Status >= 200 && f.Status < 300
}
