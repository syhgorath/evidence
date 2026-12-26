package main

import "testing"

func TestAXStatus(t *testing.T) {
	for _, c := range []struct {
		name    string
		trusted bool
		probe   []int
		want    string
	}{
		{"izin yok", false, nil, "denied"},
		{"okunuyor", true, []int{0}, "granted"},
		{"izin var görünüyor, okumalar reddediliyor", true, []int{axAPIDisabled, axAPIDisabled}, "blocked"},
		{"yalnız bir uygulamaya izin var (Chrome, listede sonda)", true, []int{axAPIDisabled, axAPIDisabled, axAPIDisabled, axAPIDisabled, 0}, "granted"},
		{"uygulama yanıt vermedi", true, []int{-25204}, "granted"},
		{"denenecek uygulama yok", true, nil, "granted"},
	} {
		if got := axStatus(c.trusted, c.probe); got != c.want {
			t.Errorf("%s: %s, beklenen %s", c.name, got, c.want)
		}
	}
}
