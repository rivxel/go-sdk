package sdk

type plugin struct{}

func New() *plugin {
	return &plugin{}
}

func (*plugin) World(func(*World)) {}

func (*plugin) OnJoin() {}

func (*plugin) OnSpawn(func(*Player)) {}
