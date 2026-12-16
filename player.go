package gosdk

type Player struct{}

func (*Player) Gamertag() string {}

func (*Player) Rank() string {}

func (*Player) SetNameTag(string) {}
