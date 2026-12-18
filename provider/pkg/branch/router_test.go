package branch

import (
	"context"
	"strings"
	"testing"

	rpc "github.com/pulumi/pulumi/sdk/v3/proto/go"
	"google.golang.org/protobuf/types/known/structpb"
)

type spy struct {
	rpc.UnimplementedResourceProviderServer
	checked    *rpc.CheckRequest
	configured *rpc.ConfigureRequest
}

func (s *spy) CheckConfig(_ context.Context, q *rpc.CheckRequest) (*rpc.CheckResponse, error) {
	s.checked = q
	return &rpc.CheckResponse{Inputs: q.News}, nil
}

func (s *spy) Configure(_ context.Context, q *rpc.ConfigureRequest) (*rpc.ConfigureResponse, error) {
	s.configured = q
	return &rpc.ConfigureResponse{}, nil
}

func settings(fields map[string]any) *structpb.Struct {
	v, err := structpb.NewStruct(fields)
	if err != nil {
		panic(err)
	}
	return v
}

func TestProviderIsolation(t *testing.T) {
	const branchURN = "urn:pulumi:test::project::test:index:Parent$" + Token + "::ci"
	const cloudURN = "urn:pulumi:test::project::alicloud:drds/polardbxInstance:PolardbxInstance::instance"
	cases := []struct {
		name  string
		input *structpb.Struct
		useDB bool
	}{
		{"cloud", settings(map[string]any{"accessKey": "mock", "secretKey": "cloud-secret"}), false},
		{"database", settings(map[string]any{"polardbxEndpoint": "localhost:3306", "polardbxUsername": "user", "polardbxPassword": "db-secret", "region": "test", "profile": "default"}), true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cloud, db := &spy{}, &spy{}
			r := Router{ResourceProviderServer: cloud, Database: db}
			_, err := r.CheckConfig(t.Context(), &rpc.CheckRequest{News: tc.input})
			if err != nil {
				t.Fatal(err)
			}
			_, err = r.Configure(t.Context(), &rpc.ConfigureRequest{Args: tc.input, Variables: map[string]string{"alicloud:config:profile": "default"}})
			if err != nil {
				t.Fatal(err)
			}
			want, other, okURN, badURN := cloud, db, cloudURN, branchURN
			if tc.useDB {
				want, other, okURN, badURN = db, cloud, branchURN, cloudURN
			}
			if want.checked == nil || want.configured == nil || other.checked != nil || other.configured != nil {
				t.Fatal("configuration went to the wrong backend")
			}
			if tc.useDB && (len(db.checked.News.Fields) != 3 || len(db.configured.Args.Fields) != 3 || len(db.configured.Variables) != 0) {
				t.Fatal("cloud fields reached the database backend")
			}
			if got, err := r.target(okURN); got != want || err != nil {
				t.Fatalf("wrong target %v", err)
			}
			if _, err := r.target(badURN); err == nil {
				t.Fatal("wrong provider binding accepted")
			}
		})
	}
}

func TestRejectUnsafeConfiguration(t *testing.T) {
	cloud, db := &spy{}, &spy{}
	r := Router{ResourceProviderServer: cloud, Database: db}
	for _, args := range []*rpc.ConfigureRequest{
		{Args: settings(map[string]any{"secretKey": "mock-secret", "polardbxEndpoint": "host:3306", "polardbxUsername": "demo"})},
		{Args: settings(map[string]any{"polardbxPassword": "mock-secret"})},
		{Variables: map[string]string{"alicloud:config:polardbxPassword": "mock-secret"}},
	} {
		if _, err := r.Configure(t.Context(), args); err == nil || strings.Contains(err.Error(), "mock-secret") {
			t.Fatal("expected sanitized rejection")
		}
	}
	if db.configured != nil || cloud.configured != nil {
		t.Fatal("invalid configuration reached backend")
	}
	dbArgs := func(host string) *structpb.Struct {
		return settings(map[string]any{"polardbxEndpoint": host, "polardbxUsername": "demo"})
	}
	if _, err := r.DiffConfig(t.Context(), &rpc.DiffRequest{Olds: dbArgs("a:3306"), News: dbArgs("b:3306")}); err == nil || !strings.Contains(err.Error(), "endpoint") {
		t.Fatal("in-place migration allowed")
	}
	if _, err := r.CheckConfig(t.Context(), &rpc.CheckRequest{Olds: dbArgs("a:3306"), News: settings(map[string]any{"region": "test"})}); err == nil {
		t.Fatal("mode change accepted")
	}
}

func TestSchema(t *testing.T) {
	spec, err := (Mixin{}).GetSpec(t.Context(), "alicloud", "4.0.1")
	if err != nil {
		t.Fatal(err)
	}
	if len(spec.Config.Required)+len(spec.Provider.RequiredInputs) != 0 {
		t.Fatal("SQL settings must be optional for cloud providers")
	}
	if !spec.Provider.InputProperties["polardbxPassword"].Secret || len(spec.Config.Variables) != 0 {
		t.Fatal("missing secret metadata")
	}
	if spec.Resources[Token].InputProperties["withData"].Default != true {
		t.Fatal("missing WITH DATA default")
	}
}

func TestBranchSQL(t *testing.T) {
	args := BranchArgs{SourceDatabase: "app"}
	if q, err := args.createStatement("ci"); err != nil || q != "CREATE BRANCH `ci` FROM `app` WITH DATA" {
		t.Fatalf("default SQL %s %v", q, err)
	}
	off := false
	args.WithData = &off
	args.IncludeTables = []string{"orders"}
	if q, err := args.createStatement("ci"); err != nil || q != "CREATE BRANCH `ci` FROM `app` WITHOUT DATA INCLUDE TABLES (`orders`)" {
		t.Fatalf("filtered SQL %s %v", q, err)
	}
	args.ExcludeTables = []string{"Orders"}
	if _, err := args.createStatement("ci"); err == nil {
		t.Fatal("overlap accepted")
	}
	if _, _, err := parseID("app/ci/extra"); err == nil {
		t.Fatal("invalid id accepted")
	}
	if _, err := quoteIdent("bad`name"); err == nil {
		t.Fatal("invalid identifier accepted")
	}
}
