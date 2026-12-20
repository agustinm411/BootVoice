package speech

import "testing"

func TestMarkup(t *testing.T) {
	cases := []struct{ text, voice, want string }{
		{"Speech-Enabled Boot, selector hablado.", "es-419",
			`<speak><voice xml:lang="en-us">Speech-Enabled Boot</voice><voice xml:lang="es-419">, selector hablado.</voice></speak>`},
		{"Bienvenido a Speech-Enabled Boot.", "es-419+f3",
			`<speak><voice xml:lang="es-419">Bienvenido a </voice><voice xml:lang="en-us">Speech-Enabled Boot</voice><voice xml:lang="es-419">.</voice></speak>`},
		{"Speech-Enabled Boot, spoken selector.", "en-us",
			`<speak>Speech-Enabled Boot, spoken selector.</speak>`},
		{`1 de 2, Tom & Jerry <beta> "x"`, "es-419",
			`<speak>1 de 2, Tom &amp; Jerry &lt;beta&gt; &quot;x&quot;</speak>`},
	}
	for _, c := range cases {
		if got := Markup(c.text, c.voice); got != c.want {
			t.Errorf("Markup(%q, %q) = %q, se esperaba %q", c.text, c.voice, got, c.want)
		}
	}
}
