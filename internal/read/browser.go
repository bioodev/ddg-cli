package read

// Browser renders a page with an external program.
type Browser struct {
	Name string
	Dump func(url string) (string, error)
}
