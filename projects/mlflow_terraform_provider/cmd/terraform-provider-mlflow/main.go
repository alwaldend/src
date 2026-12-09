package main

import (
	"context"
	"fmt"
	"os"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"

	"git.alwaldend.com/alwaldend/src/projects/mlflow_terraform_provider/internal/provider"
)

// main starts the provider process and reports startup failure to Terraform.
func main() {
	if err := providerserver.Serve(context.Background(), provider.New("0.0.0-dev"), providerserver.ServeOpts{Address: "registry.terraform.io/alwaldend/mlflow"}); err != nil {
		fmt.Fprintf(os.Stderr, "serve MLflow provider: %v\n", err)
		os.Exit(1)
	}
}
