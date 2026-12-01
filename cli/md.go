package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/tamnd/any-cli/kit"
	"github.com/tamnd/gpt2md/gpt2md"
)

// mdCmd writes a conversation as a Markdown document. It prints a document,
// not records, so it is a plain command rather than a kit operation.
type mdCmd struct {
	opt       gpt2md.RenderOptions
	noFront   bool
	keepMath  bool
	flat      bool
	out       string
	imagesDir string
	userAgent string
}

func newMdCmd() kit.Command {
	c := &mdCmd{opt: gpt2md.DefaultRenderOptions()}
	return kit.Command{
		Use:   "md <url|id|file>",
		Short: "Write a conversation as Markdown",
		Long: `Write a conversation as Markdown.

The input is a share URL, a share id, a saved share page, a JSON file, or -
for standard input. The output keeps the formulas (as $ and $$), code,
tables, links and images, and drops citation markers and tracking
parameters from links.`,
		Group: "read",
		Args:  kit.ExactArgs(1),
		Flags: c.flags,
		Run:   c.run,
	}
}

func (c *mdCmd) flags(f *kit.FlagSet) {
	f.StringVarP(&c.out, "out", "O", "", "write to this file instead of standard output")
	f.BoolVar(&c.opt.All, "all", false, "also render tool calls, tool output and reasoning in collapsed blocks")
	f.BoolVar(&c.keepMath, "keep-math", false, `keep \( \) and \[ \] math delimiters`)
	f.BoolVar(&c.noFront, "no-front-matter", false, "do not write the YAML front matter")
	f.BoolVar(&c.flat, "no-shift-headings", false, "do not nest the headings of a message under its role heading")
	f.IntVar(&c.opt.HeadingLevel, "heading-level", 2, "level of the role headings")
	f.BoolVar(&c.opt.Number, "number", false, "number the turns")
	f.BoolVar(&c.opt.TOC, "toc", false, "write a table of contents (implies --number)")
	f.StringVar(&c.opt.UserLabel, "user-label", "User", "heading text for user turns")
	f.StringVar(&c.opt.AssistantLabel, "assistant-label", "Assistant", "heading text for assistant turns")
	f.StringVar(&c.imagesDir, "images", "", "download remote images into this directory and link them locally")
	f.StringVar(&c.userAgent, "user-agent", "", "User-Agent for requests")
}

func (c *mdCmd) run(ctx context.Context, args []string) error {
	client := newLibClient(ctx, c.userAgent)
	conv, err := gpt2md.Load(ctx, client, args[0])
	if err != nil {
		return gpt2md.MapError(err)
	}
	c.opt.FrontMatter = !c.noFront
	c.opt.ShiftHeadings = !c.flat
	if c.keepMath {
		c.opt.Math = "keep"
	}
	c.opt.OnWidgetError = func(err error) {
		fmt.Fprintf(os.Stderr, "gpt2md: widget not converted: %v\n", err)
	}
	rel := ""
	if c.imagesDir != "" {
		rel = c.imagesDir
		if c.out != "" {
			if r, err := filepath.Rel(filepath.Dir(c.out), c.imagesDir); err == nil {
				rel = r
			}
		}
		rel = filepath.ToSlash(rel)
		c.opt.Figure = gpt2md.SaveFigures(c.imagesDir, rel, func(err error) {
			fmt.Fprintf(os.Stderr, "gpt2md: figure: %v\n", err)
		})
	}
	doc := gpt2md.Render(conv, c.opt)

	if c.imagesDir != "" {
		doc, err = gpt2md.LocalizeImages(ctx, client, doc, c.imagesDir, rel)
		if err != nil {
			return err
		}
	}

	if c.out == "" {
		_, err = fmt.Fprint(os.Stdout, doc)
		return err
	}
	return os.WriteFile(c.out, []byte(doc), 0o644)
}

// rawCmd prints the decoded conversation object as JSON, for debugging and
// for tools that want fields gpt2md does not model.
type rawCmd struct{ userAgent string }

func newRawCmd() kit.Command {
	c := &rawCmd{}
	return kit.Command{
		Use:   "raw <url|id|file>",
		Short: "Print the decoded conversation data as JSON",
		Group: "read",
		Args:  kit.ExactArgs(1),
		Flags: func(f *kit.FlagSet) {
			f.StringVar(&c.userAgent, "user-agent", "", "User-Agent for requests")
		},
		Run: func(ctx context.Context, args []string) error {
			client := newLibClient(ctx, c.userAgent)
			v, err := gpt2md.LoadRaw(ctx, client, args[0])
			if err != nil {
				return gpt2md.MapError(err)
			}
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			enc.SetEscapeHTML(false)
			return enc.Encode(v)
		},
	}
}

// newLibClient builds a client from the global --rate, --retries and
// --timeout flags, and the command's own --user-agent flag.
func newLibClient(ctx context.Context, ua string) *gpt2md.Client {
	gpt2md.Version = Version
	c := gpt2md.NewClient()
	if st := kit.FromContext(ctx); st != nil {
		cfg := st.Config
		if cfg.UserAgent != "" {
			c.UserAgent = cfg.UserAgent
		}
		if cfg.Rate > 0 {
			c.Rate = cfg.Rate
		}
		if cfg.Retries > 0 {
			c.Retries = cfg.Retries
		}
		if cfg.Timeout > 0 {
			c.HTTP.Timeout = cfg.Timeout
		}
	}
	if ua != "" {
		c.UserAgent = ua
	}
	return c
}
