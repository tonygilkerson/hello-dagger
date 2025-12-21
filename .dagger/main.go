package main

import (
	"context"
	"dagger/hellodagger/internal/dagger"
	"fmt"
	"math"
	"math/rand/v2"
)

type Hellodagger struct {
	// +private
	Src *dagger.Directory

	// +private
	Kubeconfig *dagger.Secret
}

func New(
	// +ignore=["site",".venv",".temp"]
	// +defaultPath="."
	src *dagger.Directory,

	kubeconfig *dagger.Secret,

) *Hellodagger {
	return &Hellodagger{
		Src: src,
		Kubeconfig: kubeconfig,
	}
}


// // starts a k3s server and stuff
// func (m *Hellodagger) GetNodes(ctx context.Context) (string, error) {
// 	k3s := dag.K3S("test")
// 	kServer := k3s.Server()

// 	kServer, err := kServer.Start(ctx)
// 	if err != nil {
// 		return "", err
// 	}

// 	// ep, err := kServer.Endpoint(ctx, dagger.ServiceEndpointOpts{Port: 80, Scheme: "http"})
// 	// if err != nil {
// 	// 	return "", err
// 	// }

// 	return dag.Container().From("alpine/helm").
// 		WithExec([]string{"apk", "add", "kubectl"}).
// 		WithEnvVariable("KUBECONFIG", "/.kube/config").
// 		WithFile("/.kube/config", k3s.Config()).
// 		// WithExec([]string{"helm", "upgrade", "--install", "--force", "--wait", "--debug", "nginx", "oci://registry-1.docker.io/bitnamicharts/nginx"}).
// 		// WithExec([]string{"sh", "-c", "while true; do curl -sS " + ep + " && exit 0 || sleep 1; done"}).Stdout(ctx)
// 		WithExec([]string{"sh", "-c", "kubectl get nodes"}).
// 		Stdout(ctx)

// }

// starts a k3s server and stuff
func (m *Hellodagger) GetNodes (ctx context.Context) (string, error)  {

	kubeConfig, _:= m.Kubeconfig.Plaintext(ctx)

	return dag.Container().From("alpine/helm").
		WithExec([]string{"apk", "add", "kubectl"}).
		WithEnvVariable("KUBECONFIG", "/.kube/config").
		WithNewFile("/.kube/config", kubeConfig).
		WithExec([]string{"sh", "-c", "kubectl get nodes"}).
		Stdout(ctx)

}

// Publish the application container after building and testing it on-the-fly
func (m *Hellodagger) Publish(
	ctx context.Context,
	// +defaultPath="/"
	source *dagger.Directory,
) (string, error) {
	_, err := m.Test(ctx, source)
	if err != nil {
		return "", err
	}
	return m.Build(source).
		Publish(ctx, fmt.Sprintf("ttl.sh/hello-dagger-%.0f", math.Floor(rand.Float64()*10000000))) //#nosec
}


// Build the application container
func (m *Hellodagger) Build(
	// +defaultPath="/"
	source *dagger.Directory,
) *dagger.Container {
	build := m.BuildEnv(source).
		WithExec([]string{"npm", "run", "build"}).
		Directory("./dist")
	return dag.Container().From("nginx:1.25-alpine").
		WithDirectory("/usr/share/nginx/html", build).
		WithExposedPort(80)
}

// Return the result of running unit tests
func (m *Hellodagger) Test(
	ctx context.Context,
	// +defaultPath="/"
	source *dagger.Directory,
) (string, error) {
	return m.BuildEnv(source).
		WithExec([]string{"npm", "run", "test:unit", "run"}).
		Stdout(ctx)
}

// Build a ready-to-use development environment
func (m *Hellodagger) BuildEnv(
	// +defaultPath="/"
	source *dagger.Directory,
) *dagger.Container {
	nodeCache := dag.CacheVolume("node")
	return dag.Container().
		From("node:21-slim").
		WithDirectory("/src", source).
		WithMountedCache("/root/.npm", nodeCache).
		WithWorkdir("/src").
		WithExec([]string{"npm", "install"})
}


// starts a k3s server and deploys a helm chart
func (m *Hellodagger) Ktest (ctx context.Context) (string, error) {
	k3s := dag.K3S("test")
	
	// kServer := k3s.Server()

	// kServer, err := kServer.Start(ctx)
	// if err != nil {
	// 	return "", err
	// }

	// ep, err := kServer.Endpoint(ctx, dagger.ServiceEndpointOpts{Port: 80, Scheme: "http"})
	// if err != nil {
	// 	return "", err
	// }

	// return k3s.Kns().Stdout(ctx)
	
	// kubeconf := k3s.Config()

	// return dag.Container().From("alpine/helm").
	// 	WithExec([]string{"apk", "add", "kubectl"}).
	// 	WithEnvVariable("KUBECONFIG", "/.kube/config").
	// 	WithFile("/.kube/config", kubeconf).
	// 	// WithExec([]string{"helm", "upgrade", "--install", "--force", "--wait", "--debug", "nginx", "oci://registry-1.docker.io/bitnamicharts/nginx"}).
	// 	WithExec([]string{"sh", "-c", "kubectl get nodes"}).Stdout(ctx)

	return k3s.Kubectl("get nodes").Stdout(ctx)

}