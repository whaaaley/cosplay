// Package layer knows the jobs that a tool does for a program, and the names that say what something does.
package layer

// Job is something a tool is needed for. Which tools there are is for the glue to know.
type Job struct {
	Name string
	// IsForReady is set when only a program with a ready screen needs it.
	IsForReady bool
}

// Jobs gives every job, in the order of docs/layer.md.
func Jobs() []Job {
	return []Job{{Name: "framework"}, {Name: "components"}, {Name: "load"}, {Name: "act"}, {Name: "calls"}, {Name: "ready", IsForReady: true}}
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
