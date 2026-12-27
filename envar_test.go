package kingpin

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEnvarSeparatorPerClause(t *testing.T) {
	t.Setenv("KINGPIN_VALUES", "red||green,blue||yellow")
	app := newTestApp()
	pairs := app.Flag("pair", "").Envar("KINGPIN_VALUES").EnvarSeparator(",").Strings()
	raw := app.Flag("raw", "").Envar("KINGPIN_VALUES").EnvarSeparator(",").String()
	items := app.Arg("items", "").EnvarSeparator("||").Envar("KINGPIN_VALUES").Strings()

	_, err := app.Parse(nil)
	assert.NoError(t, err)
	assert.Equal(t, []string{"red||green", "blue||yellow"}, *pairs)
	assert.Equal(t, "red||green,blue||yellow", *raw)
	assert.Equal(t, []string{"red", "green,blue", "yellow"}, *items)
}

func TestEnvarSeparatorPreservesEmptyValues(t *testing.T) {
	t.Setenv("KINGPIN_VALUES", ",a,, b,,")
	app := newTestApp()
	values := app.Flag("value", "").Envar("KINGPIN_VALUES").EnvarSeparator(",").Strings()

	_, err := app.Parse(nil)
	assert.NoError(t, err)
	assert.Equal(t, []string{"", "a", "", " b", ""}, *values)
}

func TestEnvarSeparatorPartialSuffix(t *testing.T) {
	t.Setenv("KINGPIN_VALUES", "a|||")
	app := newTestApp()
	values := app.Arg("items", "").Envar("KINGPIN_VALUES").EnvarSeparator("||").Strings()

	_, err := app.Parse(nil)
	assert.NoError(t, err)
	assert.Equal(t, []string{"a", "|"}, *values)
}

func TestEnvarSeparatorReset(t *testing.T) {
	t.Setenv("KINGPIN_VALUES", "a,b\r\nc\n")
	app := newTestApp()
	arg := app.Arg("values", "").Envar("KINGPIN_VALUES").EnvarSeparator(",")
	values := arg.EnvarSeparator("").Strings()

	_, err := app.Parse(nil)
	assert.NoError(t, err)
	assert.Equal(t, []string{"a,b", "c"}, *values)
}

func TestEnvarSeparatorDefaultEnvars(t *testing.T) {
	t.Setenv("TEST_PORT", "80:443")
	app := newTestApp().DefaultEnvars()
	ports := app.Flag("port", "").EnvarSeparator(":").Ints()

	_, err := app.Parse(nil)
	assert.NoError(t, err)
	assert.Equal(t, []int{80, 443}, *ports)
}

func TestEnvarSeparatorOnlySplitsEnvironmentValues(t *testing.T) {
	t.Setenv("KINGPIN_VALUES", "one,two")
	app := newTestApp()
	flag := app.Flag("flag", "").Envar("KINGPIN_VALUES").EnvarSeparator(",").Strings()
	other := app.Flag("disabled", "").Default("a,b").Envar("KINGPIN_VALUES")
	disabled := other.EnvarSeparator(",").NoEnvar().Strings()
	args := app.Arg("items", "").Envar("KINGPIN_VALUES").EnvarSeparator(",").Strings()

	_, err := app.Parse([]string{"--flag=a,b", "c,d"})
	assert.NoError(t, err)
	assert.Equal(t, []string{"a,b"}, *flag)
	assert.Equal(t, []string{"a,b"}, *disabled)
	assert.Equal(t, []string{"c,d"}, *args)
}
