package flag

import (
	"github.com/spf13/pflag"
)

type CommonSet struct {
	Debug        bool
	LogSublevels map[string]string
}

func (conf *CommonSet) BindTo(dest *FlagSet) {
	if dest == nil {
		dest = pflag.CommandLine
	}
	dest.BoolVar(&conf.Debug, CommonDebugFlag, false, `Drop the default log level to DEBUG.`)
	dest.StringToStringVar(&conf.LogSublevels, CommonLogSublevels, map[string]string{}, `Set individual subpackages to specific log levels.`)
	dest.VarPF(&helpValue{}, `help`, `h`, `Display help message and exit.`).NoOptDefVal = `true`
	dest.VarPF(&versionValue{}, `version`, `V`, `Display version information and exit.`).NoOptDefVal = `true`

	if f := dest.Lookup(CommonLogSublevels); f != nil {
		f.Value = &WrapValue{Value: f.Value, TypeFn: func() string { return `pkg1=lvl,pkgN=lvl` }}
	}
}

type DatabaseSet struct {
	Addr     string
	Name     string
	User     string
	Password string
}

func (conf *DatabaseSet) BindTo(dest *FlagSet) {
	if dest == nil {
		dest = pflag.CommandLine
	}
	dest.StringVar(&conf.Addr, DatabaseAddressFlag, ``, `The network address to connect to the database server.`)
	dest.StringVar(&conf.Name, DatabaseNameFlag, ``, `Database name to use.`)
	dest.StringVar(&conf.User, DatabaseUserFlag, ``, `Username to use when connecting to the database.`)
	dest.StringVar(&conf.Password, DatabasePasswordFlag, ``, `Password to use when connecting to the database.`)
}

type KafkaSet struct {
	Brokers   []string
	TopicsMap map[string]string
}

func (conf *KafkaSet) BindTo(dest *FlagSet) {
	if dest == nil {
		dest = pflag.CommandLine
	}
	dest.StringSliceVar(&conf.Brokers, KafkaBrokersFlag, nil, `The list of addresses used to connect to the kafka cluster.`)
	dest.StringToStringVar(&conf.TopicsMap, KafkaMutateTopicsFlag, nil, `Map for changing the used names of the kafka topics.`)

	if f := dest.Lookup(KafkaBrokersFlag); f != nil {
		f.Value = &WrapValue{Value: f.Value, TypeFn: func() string { return `addr1,addrN` }}
	}
	if f := dest.Lookup(KafkaMutateTopicsFlag); f != nil {
		f.Value = &WrapValue{Value: f.Value, TypeFn: func() string { return `old1=new1,oldN=newN` }}
	}
}

func (conf *KafkaSet) MutateTopic(topic string) string {
	if topic != `` && len(conf.TopicsMap) > 0 {
		if n, ok := conf.TopicsMap[topic]; ok {
			return n
		}
	}
	return topic
}

const (
	EnvFile = `.env`
	// EnvPathVar the name of the variable that contains the path to the file
	// that contains your environment variables.
	EnvPathVar = `ENV_PATH`
	EnvPrefix  = `ZM`

	PrimaryPort   = 7010
	SecondaryPort = 7011
	ControlPort   = 7050

	CommonDebugFlag    = `debug`
	CommonLogSublevels = `log-sublevels`

	DatabaseAddressFlag  = `db-address`
	DatabaseNameFlag     = `db-name`
	DatabaseUserFlag     = `db-user`
	DatabasePasswordFlag = `db-password`

	KafkaBrokersFlag      = `kafka-brokers`
	KafkaMutateTopicsFlag = `kafka-mutate-topics`
)
