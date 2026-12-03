package acmeui_test

import (
	"context"
	"strings"
	"testing"

	"github.com/ubgo/brick"
	"github.com/ubgo/brick/bricktest"
	scriptstarlark "github.com/ubgo/brick/contrib/script-starlark"
	"github.com/ubgo/brick/state"

	acmeui "github.com/ubgo/brick-example-library"
)

// engine builds an engine over an in-memory page with the library passed
// in, exactly as a host program would: a script engine for PriceTag's
// loader and VoteButton's action, and a state store for VoteButton.
func engine(t *testing.T, opts brick.Options, pairs ...string) *brick.Engine {
	t.Helper()
	sc, err := scriptstarlark.New(scriptstarlark.Options{})
	if err != nil {
		t.Fatal(err)
	}
	opts.Scripting = sc
	opts.State = state.Options{Store: state.NewMemoryStore(0, 0)}
	if opts.Libraries == nil {
		opts.Libraries = []brick.Library{acmeui.Library()}
	}
	return bricktest.Engine(t, opts, bricktest.Theme(pairs...))
}

func render(t *testing.T, eng *brick.Engine, page string) string {
	t.Helper()
	out, err := eng.Render(context.Background(), page, nil)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

// Each component renders the same bytes as its golden file
// (go test -update rewrites testdata/*.golden after an intended change).
func TestGolden(t *testing.T) {
	cases := map[string]string{
		"statcard": `<StatCard label="Revenue" value="12.4" unit="k USD" trend="up" delta="+8%" class="wide" />`,
		"note": `<Note tone="warning">
  <brick:prop name="title">Heads up</brick:prop>
  <p>The import runs tonight.</p>
  <brick:prop name="actions"><a href="/imports">See imports</a></brick:prop>
</Note>`,
		"pricetag": `<PriceTag amount="49" currency="EUR" discount="20" /><PriceTag amount="12.5" />`,
		"teamlist": `<TeamList />`,
		"teamlist-slot": `---
staff:
  - {name: Dana Wu, email: dana@example.com}
---
<TeamList heading="Staff" :people=".Params.staff">
  <brick:prop name="member"><a href="mailto:{{ .Slot.email }}">{{ .Slot.name }}</a></brick:prop>
</TeamList>`,
		"assets": `{{ assets }}<StatCard label="Users" value="42" />`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			eng := engine(t, brick.Options{}, "content/"+name+".brick", body)
			bricktest.Golden(t, name, []byte(render(t, eng, "content/"+name+".brick")))
		})
	}
}

// The manifest lists Tokens under global:, so a page links its stylesheet
// without writing <Tokens />.
func TestTokensAreGlobal(t *testing.T) {
	eng := engine(t, brick.Options{}, "content/index.brick", `{{ assets }}<Note><p>Hi</p></Note>`)
	out := render(t, eng, "content/index.brick")
	for _, want := range []string{"/Tokens.", "/Note."} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %s stylesheet in:\n%s", want, out)
		}
	}
}

// A value outside a prop's oneof is refused, naming the prop.
func TestOneofRefused(t *testing.T) {
	sc, err := scriptstarlark.New(scriptstarlark.Options{})
	if err != nil {
		t.Fatal(err)
	}
	eng, err := brick.New(brick.Options{
		FS:        bricktest.Theme("content/index.brick", `<StatCard label="x" value="1" trend="sideways" />`),
		Scripting: sc,
		Libraries: []brick.Library{acmeui.Library()},
	})
	if err == nil {
		_, err = eng.Render(context.Background(), "content/index.brick", nil)
	}
	if err == nil || !strings.Contains(err.Error(), "trend") {
		t.Fatalf("want an error naming trend, got %v", err)
	}
}

// PriceTag's loader refuses a discount out of range.
func TestPriceTagDiscountRange(t *testing.T) {
	eng := engine(t, brick.Options{}, "content/index.brick", `<PriceTag amount="10" discount="95" />`)
	_, err := eng.Render(context.Background(), "content/index.brick", nil)
	if err == nil || !strings.Contains(err.Error(), "discount must be between 0 and 90") {
		t.Fatalf("want the discount error, got %v", err)
	}
}

// VoteButton is stateful: a click toggles the vote on, a second click off.
func TestVoteButtonToggles(t *testing.T) {
	eng := engine(t, brick.Options{}, "content/index.brick", `<VoteButton label="Helpful" />`)
	page := bricktest.Live(t, eng, "content/index.brick")
	vote := page.Component("VoteButton")
	vote.AssertSet(t, "votes", 0)

	bricktest.AssertRendered(t, vote.Click("button"))
	vote.AssertSet(t, "votes", 1)
	vote.AssertSet(t, "voted", true)
	if !strings.Contains(vote.HTML(), `aria-pressed="true"`) {
		t.Fatalf("not pressed after a click:\n%s", vote.HTML())
	}

	vote.Click("button")
	vote.AssertSet(t, "votes", 0)
	vote.AssertSet(t, "voted", false)
}

// With a prefix every tag is renamed (<AcmeStatCard>), and only limits the
// tags the library offers; the components still find their own siblings
// and data through ~/.
func TestPrefixAndOnly(t *testing.T) {
	lib := acmeui.Library()
	lib.Prefix = "Acme"
	lib.Only = []string{"TeamList"}
	eng := engine(t, brick.Options{Libraries: []brick.Library{lib}}, "content/index.brick", `<AcmeTeamList heading="People" />`)
	out := render(t, eng, "content/index.brick")
	if !strings.Contains(out, "Alice Ng") || !strings.Contains(out, "People") {
		t.Fatalf("prefixed TeamList did not render its data:\n%s", out)
	}
}
