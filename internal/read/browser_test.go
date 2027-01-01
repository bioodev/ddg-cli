package read

import "testing"

func TestEscalation(t *testing.T) {
	s := site(t)
	calls := 0
	r := New(0, false)
	r.Browsers = []Browser{{Name: "fake", Dump: func(string) (string, error) { calls++; return "texto real", nil }}}

	if p := r.Read(s.URL + "/vacia"); p.Error == "" || calls != 0 {
		t.Fatalf("un 404 no escala: %+v", p)
	}
	if p := r.Read(s.URL + "/blocked"); !p.Blocked || calls != 0 {
		t.Fatalf("un 429 no escala: %+v", p)
	}
	if p := r.Read(s.URL + "/poco"); p.Via != "fake" || calls != 1 {
		t.Fatalf("una página casi vacía escala: %+v", p)
	}
}
