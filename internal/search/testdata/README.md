# testdata

Fixtures for tests without network.

- `lite-golang-p1.html`, `lite-golang-p2.html`: real responses from the Lite endpoint for the query `golang` (page 1 via GET, page 2 via POST of the `next_form` cursor). They contain no personal data.
- `lite-challenge.html`, `lite-empty.html`: minimal hand-written pages. The anti-bot challenge and an empty result set could not be obtained on demand, so they reproduce only the markers the scraper looks at (`anomaly-modal`, absence of `result-link`).
- `lite-sponsored.html`: trimmed from a real response (POST/GET made by this client on 2027-01-02, query `how to get rid of timeshare`): two sponsored rows followed by two organic ones. Ad tracking parameters and `rut` tokens were removed.
