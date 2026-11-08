package huya

import (
	"context"

	"github.com/tamnd/any-cli/kit"
	"github.com/tamnd/any-cli/kit/errs"
)

func init() { kit.Register(Domain{}) }

// Domain is the Huya driver for any-cli/kit.
type Domain struct{}

// Info describes the scheme and identity.
func (Domain) Info() kit.DomainInfo {
	return kit.DomainInfo{
		Scheme: "huya",
		Hosts:  []string{Host},
		Identity: kit.Identity{
			Binary: "huya",
			Short:  "Huya (虎牙) live streaming content from the terminal",
			Long: `Huya (虎牙) live streaming content from the terminal

huya reads public Huya live room data over plain HTTPS and prints clean records.
No API key required. Data is publicly visible on www.huya.com.`,
			Site: Host,
			Repo: "https://github.com/tamnd/huya-cli",
		},
	}
}

// Register installs the client factory and all operations onto app.
func (Domain) Register(app *kit.App) {
	app.SetClient(newClient)

	kit.Handle(app, kit.OpMeta{
		Name: "live", Group: "read", List: true,
		Summary: "List currently live rooms",
		Args:    []kit.Arg{{Name: "game_id", Help: "game/category ID (0 = global top)", Optional: true}},
	}, liveOp)

	kit.Handle(app, kit.OpMeta{
		Name: "room", Group: "read", Single: true,
		Summary: "Fetch one live room by numeric ID",
		Args:    []kit.Arg{{Name: "id", Help: "Huya room ID"}},
	}, roomOp)

	kit.Handle(app, kit.OpMeta{
		Name: "games", Group: "read", List: true,
		Summary: "List game/category IDs on Huya",
	}, gamesOp)

	kit.Handle(app, kit.OpMeta{
		Name: "search", Group: "read", List: true,
		Summary: "Search for live rooms by keyword",
		Args:    []kit.Arg{{Name: "query", Help: "search keyword"}},
	}, searchOp)
}

func newClient(_ context.Context, cfg kit.Config) (any, error) {
	c := NewClient()
	if cfg.UserAgent != "" {
		c.cfg.UserAgent = cfg.UserAgent
	}
	if cfg.Rate > 0 {
		c.cfg.Rate = cfg.Rate
	}
	if cfg.Retries > 0 {
		c.cfg.Retries = cfg.Retries
	}
	if cfg.Timeout > 0 {
		c.HTTP.Timeout = cfg.Timeout
	}
	return c, nil
}

type liveInput struct {
	GameID int     `kit:"arg" help:"game/category ID (0 = all)" optional:"true"`
	Limit  int     `kit:"flag,inherit" help:"max results"`
	Client *Client `kit:"inject"`
}

type roomInput struct {
	ID     int64   `kit:"arg" help:"Huya room ID"`
	Client *Client `kit:"inject"`
}

type gamesInput struct {
	Limit  int     `kit:"flag,inherit" help:"max results"`
	Client *Client `kit:"inject"`
}

type searchInput struct {
	Query  string  `kit:"arg" help:"search keyword"`
	Limit  int     `kit:"flag,inherit" help:"max results"`
	Client *Client `kit:"inject"`
}

func liveOp(ctx context.Context, in liveInput, emit func(*Stream) error) error {
	streams, err := in.Client.Live(ctx, in.GameID, in.Limit)
	if err != nil {
		return mapErr(err)
	}
	for i := range streams {
		if err := emit(&streams[i]); err != nil {
			return err
		}
	}
	return nil
}

func roomOp(ctx context.Context, in roomInput, emit func(*Stream) error) error {
	s, err := in.Client.Room(ctx, in.ID)
	if err != nil {
		return mapErr(err)
	}
	return emit(s)
}

func gamesOp(ctx context.Context, in gamesInput, emit func(*Game) error) error {
	games, err := in.Client.Games(ctx, in.Limit)
	if err != nil {
		return mapErr(err)
	}
	for i := range games {
		if err := emit(&games[i]); err != nil {
			return err
		}
	}
	return nil
}

func searchOp(ctx context.Context, in searchInput, emit func(*Stream) error) error {
	streams, err := in.Client.Search(ctx, in.Query, in.Limit)
	if err != nil {
		return mapErr(err)
	}
	for i := range streams {
		if err := emit(&streams[i]); err != nil {
			return err
		}
	}
	return nil
}

func (Domain) Classify(input string) (uriType, id string, err error) {
	return "", "", errs.Usage("huya: use 'huya live', 'huya room <id>', 'huya games', or 'huya search <query>'")
}

func (Domain) Locate(uriType, id string) (string, error) {
	return "", errs.Usage("huya has no resource type %q", uriType)
}

func mapErr(err error) error {
	return err
}
