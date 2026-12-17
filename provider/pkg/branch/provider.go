package branch

import (
	"context"
	"database/sql"
	"errors"
	"net"
	"time"

	"github.com/go-sql-driver/mysql"
	p "github.com/pulumi/pulumi-go-provider"
	"github.com/pulumi/pulumi-go-provider/infer"
	"github.com/pulumi/pulumi/pkg/v3/codegen/schema"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi/provider"
	rpc "github.com/pulumi/pulumi/sdk/v3/proto/go"
)

const Token = "alicloud:drds/polardbxBranch:PolardbxBranch"

// Mixin supplies the native resource schema to tfgen. Each server gets a fresh config.
type Mixin struct{}

func build() (p.Provider, error) {
	return infer.NewProviderBuilder().WithConfig(infer.Config(&Config{})).WithResources(infer.Resource(Branch{})).Build()
}

func (Mixin) GetSpec(ctx context.Context, name, version string) (schema.PackageSpec, error) {
	prov, err := build()
	if err != nil {
		return schema.PackageSpec{}, err
	}
	spec, err := p.GetSchema(ctx, name, version, prov)
	// Keep database settings on explicit providers. Generating ambient config
	// accessors would expose the password as a plain string in some SDKs.
	spec.Config = schema.ConfigSpec{}
	return spec, err
}

func (Mixin) GetInstance(_ context.Context, name, version string, host *provider.HostClient) (rpc.ResourceProviderServer, error) {
	prov, err := build()
	if err != nil {
		return nil, err
	}
	return p.RawServer(name, version, prov)(host)
}

// All fields are optional in the shared schema so cloud-only providers are unaffected.
type Config struct {
	Endpoint string `pulumi:"polardbxEndpoint,optional"`
	Username string `pulumi:"polardbxUsername,optional"`
	Password string `pulumi:"polardbxPassword,optional" provider:"secret"`
	TLS      *bool  `pulumi:"polardbxTls,optional"`
	db       *sql.DB
}

func (c *Config) Annotate(a infer.Annotator) {
	a.Describe(&c.Endpoint, "PolarDB-X CN host:port. Use a dedicated provider instance for database branches.")
	a.Describe(&c.Username, "PolarDB-X database user.")
	a.Describe(&c.Password, "Password of the database user.")
	a.Describe(&c.TLS, "Verify the server certificate using TLS (default true).")
}

func (c *Config) Configure(_ context.Context) error {
	host, port, err := net.SplitHostPort(c.Endpoint)
	if err != nil || host == "" || port == "" || c.Username == "" {
		return errors.New("provide polardbxEndpoint (host:port) and polardbxUsername")
	}
	cfg := mysql.NewConfig()
	cfg.Net = "tcp"
	cfg.Addr = c.Endpoint
	cfg.User = c.Username
	cfg.Passwd = c.Password
	cfg.Timeout = 15 * time.Second
	cfg.ReadTimeout = 5 * time.Minute
	cfg.WriteTimeout = time.Minute
	if boolOr(c.TLS, true) {
		cfg.TLSConfig = "true"
	}
	connector, err := mysql.NewConnector(cfg)
	if err != nil {
		return err
	}
	c.db = sql.OpenDB(connector)
	c.db.SetMaxOpenConns(4)
	c.db.SetConnMaxIdleTime(time.Minute)
	return nil
}

func getDB(ctx context.Context) (*sql.DB, error) {
	db := infer.GetConfig[Config](ctx).db
	if db == nil {
		return nil, errors.New("missing PolarDB-X connection configuration")
	}
	return db, nil
}
