package checker

import (
	"slices"

	"github.com/whaaaley/cosplay/src/layer"
	"github.com/whaaaley/cosplay/src/program"
)

// app checks the file about the whole app, notes the tool for each job, and gives the frame of its screens.
func (c *checker) app(tools map[string]string) string {
	c.tools(tools)
	for _, one := range c.file.Screens {
		c.wrong(one.Place, "a screen stands in the file of its domain")
	}
	for _, one := range c.file.Forms {
		c.wrong(one.Place, "a form or a question stands in the file of its domain")
	}
	for _, one := range c.file.Parts {
		c.wrong(one.Place, "a part stands in the file of its domain")
	}
	if c.file.Theme != nil {
		c.theme(c.file.Theme)
	}
	c.ready()
	frame := layer.Frames()[0].Name
	app := c.file.App
	if app == nil {
		return frame
	}
	if c.layout(app.Layout) {
		frame = app.Layout.Text
	}
	if len(app.Menu) > 0 && !frameOf(frame).Has("menu") {
		c.wrong(app.MenuPlace, "the frame %s has no menu", frame)
	}
	for _, one := range app.Menu {
		if screen := c.leads(one); screen != nil && len(screen.Params) > 0 {
			c.wrong(one.Place, "%s needs %s, so it can't stand in the menu", one.Text, screen.Params[0].Name.Text)
		}
	}
	return frame
}

// layout tells whether a frame was named that exists.
func (c *checker) layout(name program.Name) bool {
	if name.Text == "" {
		return false
	}
	if frameOf(name.Text).Name == "" {
		var all []string
		for _, one := range layer.Frames() {
			all = append(all, one.Name)
		}
		c.wrong(name.Place, "there is no frame %s. %s", name.Text, there(all))
		return false
	}
	return true
}

func frameOf(name string) layer.Frame {
	for _, one := range layer.Frames() {
		if one.Name == name {
			return one
		}
	}
	return layer.Frame{}
}

func (c *checker) theme(theme *program.Theme) {
	seen := map[string]bool{}
	for _, one := range theme.Settings {
		var all, values []string
		for _, setting := range layer.Settings() {
			all = append(all, setting.Name)
			if setting.Name == one.Name.Text {
				values = setting.Values
			}
		}
		switch {
		case one.Name.Text == "" || one.Value.Text == "":
		case values == nil:
			c.wrong(one.Name.Place, "%s is no setting. %s", one.Name.Text, there(all))
		case seen[one.Name.Text]:
			c.wrong(one.Name.Place, "%s stands there twice", one.Name.Text)
		case !slices.Contains(values, one.Value.Text):
			c.wrong(one.Value.Place, "there is no %s %s. %s", one.Name.Text, one.Value.Text, there(values))
		}
		seen[one.Name.Text] = true
	}
}

func (c *checker) ready() {
	seen := map[string]bool{}
	for _, one := range c.file.Ready {
		switch {
		case one.Name.Text == "":
		case !slices.Contains(layer.Ready(), one.Name.Text):
			c.wrong(one.Name.Place, "there is no ready screen %s. %s", one.Name.Text, there(layer.Ready()))
		case seen[one.Name.Text]:
			c.wrong(one.Name.Place, "%s stands there twice", one.Name.Text)
		}
		seen[one.Name.Text] = true
		if one.Whole && one.At.Text == "" {
			c.wrong(one.Place, "%s needs at: and its address", one.Name.Text)
		}
		c.address(one.Name.Text, one.At, nil)
		if one.Then != nil {
			c.goes(one.Then, scope{})
		}
	}
}

// tools notes the tool for each job.
func (c *checker) tools(tools map[string]string) {
	known := map[string]program.Name{}
	for _, use := range c.file.Uses {
		for _, name := range use.Jobs {
			job, ok := layer.Find(name.Text)
			switch {
			case name.Text == "" || use.Tool.Text == "":
				continue
			case !ok:
				c.wrong(name.Place, "%s is no job", name.Text)
				continue
			case tools[job.Name] != "":
				c.wrong(name.Place, "%s has a tool already", job.Name)
				continue
			case !slices.Contains(job.Tools(), use.Tool.Text):
				c.wrong(use.Tool.Place, "there is no tool %s for %s. %s", use.Tool.Text, job.Name, there(job.Tools()))
			default:
				known[job.Name] = use.Tool
			}
			tools[job.Name] = use.Tool.Text
		}
	}
	if set, framework := known["components"], known["framework"].Text; set.Text != "" && framework != "" && !layer.Exists(set.Text, framework) {
		c.wrong(set.Place, "%s doesn't exist for %s, and %s", set.Text, framework, do(layer.SetsFor(framework)))
	}
	for _, job := range layer.Jobs() {
		if tools[job.Name] == "" && (!job.IsForReady || len(c.file.Ready) > 0) {
			c.wrong(c.file.Place, "%s has no tool, as in use %s for %s", job.Name, job.Tools()[0], job.Name)
		}
	}
}
