// Package layer knows the tools and the jobs they do.
package layer

import "slices"

// Job is something a tool is needed for.
type Job struct {
	Name string
	// Built are the tools that work. Planned are those of docs/layer.md that don't yet.
	Built, Planned []string
	// IsForReady is set when only a program with a ready screen needs it.
	IsForReady bool
}

// Tools gives the names of all its tools.
func (j Job) Tools() []string { return slices.Concat(j.Built, j.Planned) }

// Jobs gives every job, in the order of docs/layer.md.
func Jobs() []Job {
	return []Job{
		{Name: "framework", Built: []string{"vue", "react", "svelte"}},
		{Name: "components", Built: []string{"viewport", "shadcn", "bootstrap"}, Planned: []string{"daisyui"}},
		{Name: "load", Built: []string{"tanstack"}, Planned: []string{"swr"}},
		{Name: "act", Built: []string{"tanstack"}, Planned: []string{"swr"}},
		{Name: "calls", Built: []string{"trpc"}, Planned: []string{"json", "rpc"}},
		{Name: "ready", Planned: []string{"betterAuth"}, IsForReady: true},
	}
}

// onlyFor names the frameworks that a set of components exists for. One that isn't here exists for all of them.
var onlyFor = map[string][]string{"viewport": {"vue"}}

// Exists tells whether a set of components exists for a framework.
func Exists(set, framework string) bool {
	frameworks, isLimited := onlyFor[set]
	return !isLimited || slices.Contains(frameworks, framework)
}

// SetsFor gives the sets that work for a framework.
func SetsFor(framework string) []string {
	job, _ := Find("components")
	return slices.DeleteFunc(slices.Clone(job.Built), func(set string) bool { return !Exists(set, framework) })
}

// Find gives the job with this name.
func Find(name string) (Job, bool) {
	for _, job := range Jobs() {
		if job.Name == name {
			return job, true
		}
	}
	return Job{}, false
}
