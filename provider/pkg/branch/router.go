package branch

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"

	"github.com/pulumi/pulumi/sdk/v3/go/common/resource"
	rpc "github.com/pulumi/pulumi/sdk/v3/proto/go"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/structpb"
)

// Router keeps the combined schema on the bridge but configures only one backend
// per provider instance. The standard muxer broadcasts configuration to both.
type Router struct {
	rpc.ResourceProviderServer
	Database rpc.ResourceProviderServer
	sqlMode  atomic.Bool
}

var dbKeys = map[string]bool{"polardbxEndpoint": true, "polardbxUsername": true, "polardbxPassword": true, "polardbxTls": true}

func isDB(s *structpb.Struct) bool {
	for key := range dbKeys {
		if s.GetFields()[key] != nil {
			return true
		}
	}
	return false
}

func dbOnly(s *structpb.Struct) *structpb.Struct {
	if s == nil {
		return nil
	}
	for k := range s.Fields {
		if !dbKeys[k] {
			delete(s.Fields, k)
		}
	}
	return s
}

func validate(old, news *structpb.Struct) error {
	if len(old.GetFields()) > 0 && isDB(old) != isDB(news) {
		return errors.New("use separate providers for Alibaba Cloud and PolarDB-X connections")
	}
	if !isDB(news) {
		return nil
	}
	for _, key := range []string{"accessKey", "secretKey", "securityToken", "assumeRole", "assumeRoleWithOidc", "credentialsUri", "sharedCredentialsFile"} {
		if news.GetFields()[key] != nil {
			return errors.New("do not combine cloud credentials and PolarDB-X settings on one provider")
		}
	}
	if news.GetFields()["polardbxEndpoint"] == nil || news.GetFields()["polardbxUsername"] == nil {
		return errors.New("provide polardbxEndpoint and polardbxUsername")
	}
	return nil
}

func (r *Router) CheckConfig(ctx context.Context, req *rpc.CheckRequest) (*rpc.CheckResponse, error) {
	if err := validate(req.Olds, req.News); err != nil {
		return nil, err
	}
	if !isDB(req.News) {
		return r.ResourceProviderServer.CheckConfig(ctx, req)
	}
	q := proto.Clone(req).(*rpc.CheckRequest)
	q.News = dbOnly(q.News)
	q.Olds = dbOnly(q.Olds)
	return r.Database.CheckConfig(ctx, q)
}

func (r *Router) DiffConfig(ctx context.Context, req *rpc.DiffRequest) (*rpc.DiffResponse, error) {
	if err := validate(req.Olds, req.News); err != nil {
		return nil, err
	}
	if !isDB(req.News) {
		if isDB(req.OldInputs) {
			return nil, errors.New("cannot switch from a database provider to a cloud provider")
		}
		return r.ResourceProviderServer.DiffConfig(ctx, req)
	}
	q := proto.Clone(req).(*rpc.DiffRequest)
	q.News = dbOnly(q.News)
	q.Olds = dbOnly(q.Olds)
	q.OldInputs = dbOnly(q.OldInputs)
	if old := q.Olds.GetFields()["polardbxEndpoint"]; old != nil && !proto.Equal(old, q.News.Fields["polardbxEndpoint"]) {
		return nil, errors.New("create a separate provider to change the PolarDB-X endpoint")
	}
	return r.Database.DiffConfig(ctx, q)
}

func (r *Router) Configure(ctx context.Context, req *rpc.ConfigureRequest) (*rpc.ConfigureResponse, error) {
	if err := validate(nil, req.Args); err != nil {
		return nil, err
	}
	if !isDB(req.Args) {
		// Legacy clients can send config through Variables alone.
		for key := range req.Variables {
			if dbKeys[key[strings.LastIndex(key, ":")+1:]] {
				return nil, errors.New("PolarDB-X requires structured provider configuration")
			}
		}
		return r.ResourceProviderServer.Configure(ctx, req)
	}
	q := proto.Clone(req).(*rpc.ConfigureRequest)
	q.Args = dbOnly(q.Args)
	q.Variables = nil
	res, err := r.Database.Configure(ctx, q)
	if err == nil {
		r.sqlMode.Store(true)
	}
	return res, err
}

func (r *Router) target(urn string) (rpc.ResourceProviderServer, error) {
	if !resource.URN(urn).IsValid() {
		return nil, errors.New("invalid resource URN")
	}
	if string(resource.URN(urn).Type()) == Token {
		if !r.sqlMode.Load() {
			return nil, errors.New("PolardbxBranch requires a provider with polardbxEndpoint and polardbxUsername")
		}
		return r.Database, nil
	}
	if r.sqlMode.Load() {
		return nil, errors.New("use a separate Alibaba Cloud provider for cloud resources")
	}
	return r.ResourceProviderServer, nil
}

func (r *Router) Check(ctx context.Context, req *rpc.CheckRequest) (*rpc.CheckResponse, error) {
	server, err := r.target(req.Urn)
	if err != nil {
		return nil, err
	}
	return server.Check(ctx, req)
}

func (r *Router) Diff(ctx context.Context, req *rpc.DiffRequest) (*rpc.DiffResponse, error) {
	server, err := r.target(req.Urn)
	if err != nil {
		return nil, err
	}
	return server.Diff(ctx, req)
}

func (r *Router) Create(ctx context.Context, req *rpc.CreateRequest) (*rpc.CreateResponse, error) {
	server, err := r.target(req.Urn)
	if err != nil {
		return nil, err
	}
	return server.Create(ctx, req)
}

func (r *Router) Read(ctx context.Context, req *rpc.ReadRequest) (*rpc.ReadResponse, error) {
	server, err := r.target(req.Urn)
	if err != nil {
		return nil, err
	}
	return server.Read(ctx, req)
}

func (r *Router) Update(ctx context.Context, req *rpc.UpdateRequest) (*rpc.UpdateResponse, error) {
	server, err := r.target(req.Urn)
	if err != nil {
		return nil, err
	}
	return server.Update(ctx, req)
}

func (r *Router) Delete(ctx context.Context, req *rpc.DeleteRequest) (*emptypb.Empty, error) {
	server, err := r.target(req.Urn)
	if err != nil {
		return nil, err
	}
	return server.Delete(ctx, req)
}

func (r *Router) Invoke(ctx context.Context, req *rpc.InvokeRequest) (*rpc.InvokeResponse, error) {
	if r.sqlMode.Load() {
		return nil, errors.New("use a cloud provider for this operation")
	}
	return r.ResourceProviderServer.Invoke(ctx, req)
}

func (r *Router) Call(ctx context.Context, req *rpc.CallRequest) (*rpc.CallResponse, error) {
	if r.sqlMode.Load() {
		return nil, errors.New("use a cloud provider for this operation")
	}
	return r.ResourceProviderServer.Call(ctx, req)
}

func (r *Router) Construct(ctx context.Context, req *rpc.ConstructRequest) (*rpc.ConstructResponse, error) {
	if r.sqlMode.Load() {
		return nil, errors.New("use a cloud provider for this operation")
	}
	return r.ResourceProviderServer.Construct(ctx, req)
}

func (r *Router) Cancel(ctx context.Context, req *emptypb.Empty) (*emptypb.Empty, error) {
	if r.sqlMode.Load() {
		return r.Database.Cancel(ctx, req)
	}
	return r.ResourceProviderServer.Cancel(ctx, req)
}
