package command_test

import (
	"strings"
	"testing"
)

func TestASetHasToExistForTheFramework(t *testing.T) {
	for _, framework := range []string{"react", "svelte"} {
		app := swapped(t, "app.cosplay", "use vue for", "use "+framework+" for")
		want := "app.cosplay:4:5: viewport doesn't exist for " + framework + ", and shadcn and bootstrap do\n1 problem in 1 file\n"
		folder := program(t, map[string]string{"app.cosplay": app})
		if out, problems, status := run(folder, "check"); out != "" || problems != want || status != 1 {
			t.Errorf("%s: got %q, %d and\n%s", framework, out, status, problems)
		}
	}
	// The order of the lines doesn't matter.
	turned := strings.Replace(swapped(t, "app.cosplay", "use vue for framework\n", ""), "use viewport for components\n", "use viewport for components\nuse react for framework\n", 1)
	want := "app.cosplay:3:5: viewport doesn't exist for react, and shadcn and bootstrap do\n1 problem in 1 file\n"
	if _, problems, _ := run(program(t, map[string]string{"app.cosplay": turned}), "check"); problems != want {
		t.Errorf("the other way round: got %s", problems)
	}
}

func TestOfAnUnknownToolOnlyThatIsSaid(t *testing.T) {
	for _, try := range []struct{ framework, set, want string }{
		{"wobble", "viewport", "app.cosplay:3:5: there is no tool wobble for framework. There are vue, react and svelte\n1 problem in 1 file\n"},
		{"react", "wobble", "app.cosplay:4:5: there is no tool wobble for components. There are viewport, shadcn, bootstrap and daisyui\n1 problem in 1 file\n"},
	} {
		app := strings.Replace(swapped(t, "app.cosplay", "use vue for", "use "+try.framework+" for"), "use viewport for", "use "+try.set+" for", 1)
		if _, problems, status := run(program(t, map[string]string{"app.cosplay": app}), "check"); problems != try.want || status != 1 {
			t.Errorf("%s with %s: got %d and %s", try.framework, try.set, status, problems)
		}
	}
}
