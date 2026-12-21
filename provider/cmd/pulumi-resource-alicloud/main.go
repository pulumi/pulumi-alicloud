// Copyright 2016-2018, Pulumi Corporation.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

//go:generate go run ./generate.go

package main

import (
	"context"
	_ "embed"
	"os"

	"github.com/pulumi/pulumi/sdk/v3/go/common/util/cmdutil"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi/provider"
	rpc "github.com/pulumi/pulumi/sdk/v3/proto/go"

	"github.com/pulumi/pulumi-terraform-bridge/v3/pkg/tfbridge"

	alicloud "github.com/pulumi/pulumi-alicloud/provider/v4"
	"github.com/pulumi/pulumi-alicloud/provider/v4/pkg/branch"
	"github.com/pulumi/pulumi-alicloud/provider/v4/pkg/version"
)

//go:embed schema-embed.json
var pulumiSchema []byte

func main() {
	info := alicloud.Provider()
	for _, arg := range os.Args[1:] {
		switch arg {
		case "-version", "--version", "-get-provider-info", "--get-provider-info", "--help", "-h":
			tfbridge.Main("alicloud", version.Version, info, pulumiSchema)
			return
		}
	}
	ctx := context.Background()
	info.P.InitLogging(ctx)
	// tfgen uses MuxWith for the combined SDK. Route configuration explicitly at runtime.
	info.MuxWith = nil
	err := provider.Main("alicloud", func(host *provider.HostClient) (rpc.ResourceProviderServer, error) {
		cloud := tfbridge.NewProvider(ctx, host, "alicloud", version.Version, info.P, info, pulumiSchema)
		db, err := (branch.Mixin{}).GetInstance(ctx, "alicloud", version.Version, host)
		if err != nil {
			return nil, err
		}
		return &branch.Router{ResourceProviderServer: cloud, Database: db}, nil
	})
	if err != nil {
		cmdutil.ExitError(err.Error())
	}
}
