package types

type ClientList map[*Client]bool
type Client interface {
	Close()
}

type ClientManager interface {
	RemoveClient(cli Client)
}
