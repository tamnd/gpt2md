package gpt2md

import (
	"context"
	"errors"

	"github.com/tamnd/any-cli/kit"
	"github.com/tamnd/any-cli/kit/errs"
)

// domain.go exposes gpt2md as a kit Domain. The same Domain builds the
// standalone binary (see cli.NewApp) and lets a host such as ant enable the
// gpt2md:// scheme with a blank import:
//
//	import _ "github.com/tamnd/gpt2md/gpt2md"
func init() { kit.Register(Domain{}) }

// Domain is the gpt2md driver.
type Domain struct{}

// Info describes the scheme, the hosts a pasted link is matched against, and
// the identity of the binary.
func (Domain) Info() kit.DomainInfo {
	return kit.DomainInfo{
		Scheme: "gpt2md",
		Hosts:  []string{Host, "chat.openai.com"},
		Identity: kit.Identity{
			Binary: "gpt2md",
			Short:  "Convert shared chat conversations to clean Markdown.",
			Long: `Convert shared chat conversations to clean Markdown.

gpt2md reads a shared conversation from a share URL, a share id, a saved
page or a JSON file, and writes Markdown with the formulas, code, tables,
links and images of the conversation. No account and no API key.

  gpt2md md https://chatgpt.com/share/<id> -O chat.md
  gpt2md messages chat.html -o table
  gpt2md get <id> -o json`,
			Site: Host,
			Repo: "https://github.com/tamnd/gpt2md",
		},
	}
}

// Register installs the client factory and the record operations.
func (Domain) Register(app *kit.App) {
	app.SetClient(newClient)

	kit.Handle(app, kit.OpMeta{Name: "get", Group: "read", Single: true,
		Summary: "Read a conversation as one record", URIType: "share", Resolver: true,
		Args: []kit.Arg{{Name: "ref", Help: "share URL, share id, page file or JSON file"}}}, getConversation)

	kit.Handle(app, kit.OpMeta{Name: "messages", Group: "read", List: true,
		Summary: "List the messages of a conversation", URIType: "share",
		Args: []kit.Arg{{Name: "ref", Help: "share URL, share id, page file or JSON file"}}}, listMessages)
}

func newClient(_ context.Context, cfg kit.Config) (any, error) {
	c := NewClient()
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
	return c, nil
}

type convRef struct {
	Ref    string  `kit:"arg" help:"share URL or share id"`
	Client *Client `kit:"inject"`
}

type msgRef struct {
	Ref    string  `kit:"arg" help:"share URL or share id"`
	All    bool    `kit:"flag" help:"include tool calls, tool output, reasoning and hidden messages"`
	Limit  int     `kit:"flag,inherit" help:"max results"`
	Client *Client `kit:"inject"`
}

func getConversation(ctx context.Context, in convRef, emit func(*Conversation) error) error {
	c, err := LoadShare(ctx, in.Client, in.Ref)
	if err != nil {
		return MapError(err)
	}
	c.Markdown = Render(c, DefaultRenderOptions())
	return emit(c)
}

func listMessages(ctx context.Context, in msgRef, emit func(*Message) error) error {
	c, err := LoadShare(ctx, in.Client, in.Ref)
	if err != nil {
		return MapError(err)
	}
	n := 0
	for i := range c.Messages {
		m := &c.Messages[i]
		if !in.All && !m.Visible {
			continue
		}
		if err := emit(m); err != nil {
			return err
		}
		n++
		if in.Limit > 0 && n >= in.Limit {
			break
		}
	}
	return nil
}

// Classify turns a share URL or id into the canonical (type, id) with no
// network access.
func (Domain) Classify(input string) (uriType, id string, err error) {
	id, err = ShareID(input)
	if err != nil {
		return "", "", errs.Usage("not a shared conversation: %q", input)
	}
	return "share", id, nil
}

// Locate is the inverse of Classify.
func (Domain) Locate(uriType, id string) (string, error) {
	if uriType != "share" {
		return "", errs.Usage("gpt2md has no resource type %q", uriType)
	}
	return ShareURL(id), nil
}

// MapError converts library errors to the kit kinds that carry exit codes.
func MapError(err error) error {
	switch {
	case errors.Is(err, ErrBlocked):
		return errs.NeedAuth("%s", err.Error())
	case errors.Is(err, ErrUnavailable):
		return errs.Network("%s", err.Error())
	case errors.Is(err, ErrNotFound):
		return errs.NotFound("%s", err.Error())
	case errors.Is(err, ErrRateLimited):
		return errs.RateLimited("%s", err.Error())
	case errors.Is(err, ErrBadRef):
		return errs.Usage("%s", err.Error())
	}
	return err
}
