// pipeline.go runs the project's pipeline in containers with Dagger.
// Run it from the project root: go run pipeline.go
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"dagger.io/dagger"
)

// baseImage is a floating tag: uv.lock pins every Python package, but the
// image itself can change when the tag moves (see Limitations in the README).
const baseImage = "ghcr.io/astral-sh/uv:python3.13-bookworm"

// Azure: the CLI image and the app that az_setup.md created once by hand.
const (
	azureCLIImage      = "mcr.microsoft.com/azure-cli"
	azureApp           = "mlops-itu-jtk"
	azureResourceGroup = "mlops-itu-rg"
)

func main() {
	ctx := context.Background()
	if err := run(ctx); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run connects to Dagger and chains the stages in order. The cheap unit tests
// come first, so a broken change fails before the slow training. The model is
// tested after export, so only a tested model can be published.
func run(ctx context.Context) error {
	client, err := dagger.Connect(ctx, dagger.WithLogOutput(os.Stderr))
	if err != nil {
		return fmt.Errorf("connect to Dagger: %w", err)
	}
	defer client.Close()

	base := baseContainer(client)
	tested := unitTestStage(base)
	withData := dataStage(tested)

	trained := trainStage(withData)
	exported := exportStage(trained)
	modelTested := predictStage(exported)

	// Nothing runs until a result is requested; Sync runs all stages above.
	if _, err := modelTested.Sync(ctx); err != nil {
		return fmt.Errorf("pipeline failed: %w", err)
	}

	// Copy the tested model and the results from the container to the host.
	if _, err := modelTested.Directory("/app/models/model").Export(ctx, "models/model"); err != nil {
		return fmt.Errorf("export model: %w", err)
	}
	if _, err := modelTested.Directory("/app/artifacts").Export(ctx, "artifacts"); err != nil {
		return fmt.Errorf("export artifacts: %w", err)
	}
	// Stop if the exported folder is not a complete MLflow model.
	if err := checkArtifact("models/model"); err != nil {
		return fmt.Errorf("pipeline failed: %w", err)
	}

	// Publish and deploy only on main: main is protected and only changes
	// through reviewed PRs (Decision-04). A PR run stops after the model test.
	if os.Getenv("GITHUB_REF") == "refs/heads/main" {
		// Tag the image with the commit SHA instead of "latest", so every running
		// image can be traced back to its commit and rolled back (Decision-09).
		sha, err := currentCommitSHA()
		if err != nil {
			return fmt.Errorf("pipeline failed: %w", err)
		}
		imgRef, err := imageRef("Niels04", sha)
		if err != nil {
			return fmt.Errorf("pipeline failed: %w", err)
		}

		if err := publishStage(ctx, client, modelTested, "Niels04", imgRef); err != nil {
			return fmt.Errorf("pipeline failed: %w", err)
		}

		// Log in to Azure with a short-lived OIDC token instead of a stored
		// password. Azure only trusts tokens from main in this repository (Decision-15).
		federatedToken, err := getGitHubOIDCToken(ctx)
		if err != nil {
			return fmt.Errorf("get Azure OIDC token: %w", err)
		}

		// Deploy: move the Azure app to the image published above.
		if _, err := deployStage(client, imgRef, federatedToken).Sync(ctx); err != nil {
			return fmt.Errorf("deploy failed: %w", err)
		}
	}

	fmt.Println("Pipeline finished")

	return nil
}

// -------- PIPELINE STEPS

// baseContainer copies the project into a Python container and installs
// exactly the packages locked in uv.lock. Local state (the virtual environment,
// earlier models, MLflow state, downloaded pictures) is left out, so a local
// run starts as clean as a CI run. The uv cache is kept between runs, so
// packages are not downloaded again.
func baseContainer(client *dagger.Client) *dagger.Container {
	source := client.Host().Directory(".", dagger.HostDirectoryOpts{
		Exclude: []string{".venv", "artifacts", "models/model", "mlflow-state", "data/images/raw", "data/test/*.jpg"},
	})
	return client.Container().
		From(baseImage).
		WithMountedCache("/root/.cache/uv", client.CacheVolume("uv-cache")).
		WithEnvVariable("UV_LINK_MODE", "copy").
		WithDirectory("/app", source).
		WithWorkdir("/app").
		WithExec([]string{"uv", "sync", "--frozen"})
}

// unitTestStage runs only the unit tests (tests/test_units.py). They need no
// data or trained model, so they can run before the slow stages.
func unitTestStage(c *dagger.Container) *dagger.Container {
	return c.WithExec([]string{"uv", "run", "pytest", "tests/test_units.py"})
}

// predictStage runs all tests in tests/, including test_model.py, which compares
// the trained model with the reference results (Decision-14). Despite its name,
// it tests the model; it does not serve predictions.
func predictStage(c *dagger.Container) *dagger.Container {
	return c.WithExec([]string{"uv", "run", "pytest"})
}

// dataStage fetches the metadata lists tracked by DVC. The pictures themselves
// are downloaded later, in the train stage (Decision-08).
func dataStage(c *dagger.Container) *dagger.Container {
	return c.WithExec([]string{"uv", "run", "dvc", "pull"})
}

// trainStage downloads the images and trains the model with the training script.
func trainStage(c *dagger.Container) *dagger.Container {
	return c.WithExec([]string{"uv", "run", "python", "vial_classifier/modeling/train.py"})
}

// exportStage promotes the newly trained model in the MLflow registry and exports it to models/model.
func exportStage(c *dagger.Container) *dagger.Container {
	return c.WithExec([]string{"uv", "run", "python", "vial_classifier/modeling/export.py"})
}

// deployStage moves the Azure Container App to the newly published image.
// It runs the Azure CLI in a container and logs in with the OIDC token from
// GitHub (a federated credential), so no password is stored anywhere and no
// browser is needed. The IDs and the token reach the container as Dagger
// secrets, so they never appear in the logs. The app itself was created once
// by hand with az_setup.md; this stage only updates its image.
func deployStage(client *dagger.Client, imgRef string, federatedToken string) *dagger.Container {
	if os.Getenv("AZURE_CLIENT_ID") == "" {
		panic("AZURE_CLIENT_ID is missing")
	}
	if os.Getenv("AZURE_TENANT_ID") == "" {
		panic("AZURE_TENANT_ID is missing")
	}
	if os.Getenv("AZURE_SUBSCRIPTION_ID") == "" {
		panic("AZURE_SUBSCRIPTION_ID is missing")
	}
	if federatedToken == "" {
		panic("federated token is empty")
	}

	clientID := client.SetSecret("azure-client-id", os.Getenv("AZURE_CLIENT_ID"))
	tenantID := client.SetSecret("azure-tenant-id", os.Getenv("AZURE_TENANT_ID"))
	token := client.SetSecret("azure-federated-token", federatedToken)

	return client.Container().
		From(azureCLIImage).
		WithSecretVariable("AZURE_CLIENT_ID", clientID).
		WithSecretVariable("AZURE_FEDERATED_TOKEN", token).
		WithSecretVariable("AZURE_TENANT_ID", tenantID).
		WithEnvVariable("AZURE_SUBSCRIPTION_ID", os.Getenv("AZURE_SUBSCRIPTION_ID")).
		// sh -c fills in the variables; az itself would not.
		WithExec([]string{"sh", "-c",
			`az login --service-principal -u "$AZURE_CLIENT_ID" --tenant "$AZURE_TENANT_ID" --federated-token "$AZURE_FEDERATED_TOKEN"`}).
		WithExec([]string{
			"sh", "-c",
			`az account set --subscription "$AZURE_SUBSCRIPTION_ID"`,
		}).
		// containerapp is an az extension; install it without asking.
		WithExec([]string{"az", "config", "set", "extension.use_dynamic_install=yes_without_prompt"}).
		WithExec([]string{"az", "containerapp", "update",
			"--name", azureApp,
			"--resource-group", azureResourceGroup,
			"--image", imgRef})
}

// ------- UTILITY FUNCTIONS

// imageRef returns the name of our serving image on GHCR.
func imageRef(owner, sha string) (string, error) {
	if owner == "" || sha == "" {
		return "", errors.New("owner and sha must not be empty")
	}
	// GHCR only accepts lowercase names, so "Niels04" becomes "niels04".
	return "ghcr.io/" + strings.ToLower(owner) + "/model-serve:" + sha, nil

}

// publishStage builds the serving image from the tested container's /app, so
// only a model that passed the tests is packaged, and pushes it to GHCR. The
// Dockerfile copies only the code, the model and the drift baseline.
func publishStage(ctx context.Context, client *dagger.Client, tested *dagger.Container, owner, ref string) error {
	tokenValue := os.Getenv("GITHUB_TOKEN")
	if tokenValue == "" {
		return errors.New("GITHUB_TOKEN is required to publish to GHCR")
	}

	token := client.SetSecret("ghcr-token", tokenValue)
	image := tested.Directory("/app").DockerBuild(dagger.DirectoryDockerBuildOpts{
		Dockerfile: "docker/Dockerfile.model-serve",
	})

	if _, err := image.WithRegistryAuth("ghcr.io", owner, token).Publish(ctx, ref); err != nil {
		return fmt.Errorf("publish image %s: %w", ref, err)
	}
	return nil
}

// currentCommitSHA returns the SHA of the current commit: from GITHUB_SHA in CI,
// otherwise from git on the local machine.
func currentCommitSHA() (string, error) {
	if sha := strings.TrimSpace(os.Getenv("GITHUB_SHA")); sha != "" {
		return sha, nil
	}

	output, err := exec.Command("git", "rev-parse", "HEAD").Output()
	if err != nil {
		return "", fmt.Errorf("determine commit SHA: %w", err)
	}

	sha := strings.TrimSpace(string(output))
	if sha == "" {
		return "", fmt.Errorf("commit SHA is empty")
	}
	return sha, nil
}

// checkArtifact returns an error if dir does not contain an exported MLflow model.
func checkArtifact(dir string) error {
	if _, err := os.Stat(filepath.Join(dir, "MLmodel")); err != nil {
		return fmt.Errorf("no MLflow model in %s: %w", dir, err)
	}
	return nil
}

// getGitHubOIDCToken requests a short-lived OIDC token from GitHub. It only
// works in CI, where ci.yml grants "id-token: write". The audience below is the
// one Azure expects for federated credentials.
func getGitHubOIDCToken(ctx context.Context) (string, error) {
	requestURL := os.Getenv("ACTIONS_ID_TOKEN_REQUEST_URL")
	requestToken := os.Getenv("ACTIONS_ID_TOKEN_REQUEST_TOKEN")

	if requestURL == "" || requestToken == "" {
		return "", errors.New("GitHub OIDC environment variables are missing")
	}

	u, err := url.Parse(requestURL)
	if err != nil {
		return "", fmt.Errorf("parse OIDC request URL: %w", err)
	}

	query := u.Query()
	query.Set("audience", "api://AzureADTokenExchange")
	u.RawQuery = query.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return "", fmt.Errorf("create OIDC request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+requestToken)
	req.Header.Set("Accept", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("request GitHub OIDC token: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("GitHub OIDC request failed: HTTP %d", resp.StatusCode)
	}

	var result struct {
		Value string `json:"value"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("decode OIDC response: %w", err)
	}

	if result.Value == "" {
		return "", errors.New("GitHub returned an empty OIDC token")
	}

	return result.Value, nil
}
