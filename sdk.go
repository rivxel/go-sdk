package sdk

type plugin struct{}

func New() *plugin {
	return &plugin{}
}

func (*plugin) OnSpawn(func(*Player)) {}
