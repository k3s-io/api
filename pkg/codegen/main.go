package main

import (
	v1 "github.com/k3s-io/api/k3s.cattle.io/v1"
	controllergen "github.com/rancher/wrangler/v3/pkg/controller-gen"
	"github.com/rancher/wrangler/v3/pkg/controller-gen/args"
)

var (
	basePackage = "github.com/k3s-io/k3s/types"
)

func main() {
	controllergen.Run(args.Options{
		OutputPackage: "github.com/k3s-io/api/pkg/generated",
		Boilerplate:   "scripts/boilerplate.go.txt",
		Groups: map[string]args.Group{
			"k3s.cattle.io": {
				Types: []interface{}{
					v1.Addon{},
					v1.ETCDSnapshotFile{},
				},
				GenerateTypes:           true,
				GenerateClients:         true,
				GenerateOpenAPI:         true,
				OpenAPIModelPackageName: "io.cattle.k3s.v1",
				OpenAPIDependencies: []string{
					"k8s.io/apimachinery/pkg/apis/meta/v1",
					"k8s.io/apimachinery/pkg/runtime",
					"k8s.io/apimachinery/pkg/version",
					"k8s.io/apimachinery/pkg/api/resource",
					"k8s.io/apimachinery/pkg/util/intstr",
				},
			},
		},
	})
}
