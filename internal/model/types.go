package model

// Job is the unit of work: one URL to scrape
type Job struct {
	URL string
}

// Result is what we get after scraping
type Result struct {
	URL   string
	Title string
	Err   error
}
