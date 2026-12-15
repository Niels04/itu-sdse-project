# ITU BDS MLOPS'26 - Project (V2)

This project classifies pictures of pharmaceutical vials as clean (0) or defective (1) with a small CNN (see the [dataset description](docs/pharmaceutical-vial-dataset.md)). We turned the teachers' two notebooks into a Python package and a Dagger pipeline in Go. GitHub Actions runs the pipeline to test, train and export the model, and on main to deploy it to Azure.

## Task Description

The task description that this repository aims to live up to can be found [here.](task.md)

## Setup Guide

Follow these steps to clone, set up, and run the project locally:

1. **Clone the repository:**
   ```bash
   git clone https://github.com/Niels04/itu-sdse-project.git
   ```

2. **Navigate into the project directory:**
   ```bash
   cd itu-sdse-project
   ```

3. **Restore the project environment:**
   ```bash
   uv sync
   ```

4. **Run the pipeline:**
   ```bash
   go run pipeline.go
   ```
   This runs the whole pipeline locally in containers: unit tests, `dvc pull`, training, export and the model test (see [Pipeline](#pipeline)). The exported MLflow model lands in `models/model/`. The pipeline only builds, publishes and deploys the serving image when it runs on main in CI; to build and run the image yourself, see [Serving](#serving).


## Inference Example Commands (Linux/Mac)

The following commands demonstrate how to interact with the deployed inference API.

### 1. Health Check

```bash
curl -i https://mlops-itu-jtk.blackmoss-d80ae7ed.germanywestcentral.azurecontainerapps.io/health
```

Checks whether the inference API is running and responding to requests.

### 2. Model Version

```bash
curl -i https://mlops-itu-jtk.blackmoss-d80ae7ed.germanywestcentral.azurecontainerapps.io/version
```

Returns the currently deployed model version and its training timestamp.

### 3. Drift Detection

```bash
curl -i https://mlops-itu-jtk.blackmoss-d80ae7ed.germanywestcentral.azurecontainerapps.io/drift
```

Retrieves model drift monitoring information, including detected drift, sample counts, and class distribution changes.

### 4. Inference for one Image
```bash
base64 < image.jpg | tr -d '\n' > img.b64
```
Encode an image in base64.
```bash
jq -n --rawfile img img.b64 '{instances: [$img]}' > payload.json
```
Embed the base64-encoded image into a json payload.
```bash
curl -X POST https://mlops-itu-jtk.blackmoss-d80ae7ed.germanywestcentral.azurecontainerapps.io/invocations \
  -H "Content-Type: application/json" \
  -d @payload.json
```
Send the json payload for inference. Example output:
```json
{"predictions": {"predictions": [1], "confidences": [0.5144], "raw_outputs": [0.5144], "num_samples": 1}}
```
   * Packages the model into a Docker container and saves it locally in models/model
   * Publishes the docker container to ghcr
   * Updates the Azure Containerapp to the new image.
    ``
## Azure Setup

See the instructions [here.](az_setup.md)

## Project Structure

The Python package `vial_classifier/` follows the Cookiecutter Data Science layout, while `data/`, `docs/` and `notebooks/` keep the teachers' folders (see [Decision-06](docs/decision_log.md)). All choices and their trade-offs are in the [decision log](docs/decision_log.md).

### How the parts work together

```mermaid
flowchart LR
    PR[Pull request or push] --> CI[ci.yml]
    CI --> GT[Go tests]
    GT --> P[pipeline.go]
    P --> U[Unit tests] --> D[dvc pull] --> T[Train] --> E[Export] --> M[Model test]
    M -- only on main --> PUB[Publish image to GHCR] --> DEP[Deploy to Azure]
    RT[retrain.yml, every Monday] -- drift found --> CI
    DEP --> API[Serving API: /health, /invocations, /drift]
    API -. drift log .-> RT
```

### Folders and files

```text
.
├── .github/workflows/
│   ├── ci.yml                  Go tests + Dagger pipeline on every PR and on main
│   └── retrain.yml             weekly /drift check that restarts ci.yml when drift is found
├── data/                       DVC files for the metadata lists; the pictures are downloaded at run time
├── docker/
│   └── Dockerfile.model-serve  slim serving image
├── docs/                       decision log, architecture diagrams, dataset description
├── infra/azure/app.yaml        Azure Container App spec
├── notebooks/                  the teachers' original notebooks (reference only)
├── scripts/
│   └── capture_reference.sh    runs the notebooks to record the reference results for the model test
├── tests/
│   ├── test_units.py           unit tests (data split, model output shape)
│   ├── test_model.py           compares the trained model with the reference results
│   └── fixtures/               the reference results
├── vial_classifier/            the Python package
│   ├── config.py               paths and parameters
│   ├── dataset.py              downloads, loads and splits the pictures
│   ├── features.py             image transforms
│   ├── tracking.py             MLflow setup
│   ├── monitoring.py           drift baseline and drift tests
│   ├── serve.py                FastAPI in front of the MLflow scoring server
│   └── modeling/
│       ├── model.py            the CNN architecture (SimpleCNN)
│       ├── train.py            training, evaluation, the serving wrapper and logging to MLflow
│       └── export.py           picks the model to serve and exports it to models/model
├── pipeline.go                 the Dagger pipeline: unit tests, data, train, export, model test; on main also publish and deploy
├── pipeline_test.go            Go unit tests for the pipeline's helper functions
├── pyproject.toml, uv.lock     the locked Python environment
├── az_setup.md                 one-time Azure setup
└── task.md                     the teachers' task description
```

A pipeline run writes `models/model/` and `artifacts/` to your folder; running the notebooks or `train.py` directly also creates `mlflow-state/`. None of them are in Git.

## Pipeline
### Prerequisites
- [Go](https://go.dev/dl/)
- [Docker](https://docs.docker.com/get-docker/), running
- [uv](https://docs.astral.sh/uv/)

### Local Run
From the repository root:
```
go run pipeline.go
```
The first run can take a long time, as the packages are being downloaded.
It ends with `Pipeline finished`.

### The Stages in Order
1. Unit Test: `tests/test_units.py` with pytest.
2. Data: `dvc pull` restores the metadata files from the DVC cache committed to the repository.
3. Train: `vial_classifier/modeling/train.py` downloads the images, trains
   the model and writes the results and the drift baseline.
4. Export: `vial_classifier/modeling/export.py` promotes the newly trained model
   in the MLflow registry and exports it as an MLflow model.
5. Model Test: pytest checks the new results against the reference results
   in `tests/fixtures/` and that the model answers the test images.

### Where the Result Lands
- `models/model/`: the exported MLflow model
- `artifacts/`: results, drift baseline and image statistics

### Run Tests Separately
```
go test -v .
uv run pytest tests/test_units.py
```
`tests/test_model.py` needs the test pictures, which only exist inside the pipeline's container, so it runs in stage 5 (Model Test).

### CI
- `.github/workflows/ci.yml` runs the same pipeline on every pull request and on every push to main, and uploads the exported model (`models/model/`) as the workflow artifact `model`. On main, the pipeline also publishes the serving image to GHCR and deploys it to Azure.

### Retraining
- `.github/workflows/retrain.yml` checks /drift scheduled every Monday and restarts CI if drift is reported.


## Serving

### Serving image
The serving image runs the model as a web service. It uses Python 3.13 and the locked runtime dependencies from `uv.lock`. It includes the `vial_classifier` package, the exported MLflow model in `models/model`, and `artifacts/drift_baseline_stats.json`, which `/drift` uses for comparison. It leaves out training and test images, the local MLflow history, and development tools such as pytest and ruff because the serving container needs the exported model and its baseline, not the training environment.

Build the model and baseline from the project root, then build and run the image:

```bash
go run pipeline.go
```
Build the serving image from the project root:

```bash
docker build -f docker/Dockerfile.model-serve -t model-serve .
```
Run the image, mapping port 5001 on your machine to the container:

```bash
docker run --rm -p 5001:5001 model-serve
```
The container runs vial_classifier.serve on port 5001. That FastAPI app starts MLflow’s scoring server as a subprocess on the internal port 5002 and forwards inference requests to it. FastAPI adds the health, version, and drift routes around the scoring server.

### Publish and deploy

On a push to `main`, `.github/workflows/ci.yml` runs the Go tests and then `pipeline.go` in Dagger. The pipeline runs unit tests, fetches DVC metadata, trains and exports the model, and runs the model tests. Only after those tests pass does the `main` branch path build the serving image from the tested pipeline container and publish it to GHCR. The tag is the commit SHA, in the form `ghcr.io/niels04/model-serve:<commit-sha>`, which links the image to the commit that produced it. Pull request runs stop before publishing and deployment.

After publishing, the pipeline gets a short-lived GitHub OIDC token and uses Azure CLI in a container to update the existing Azure Container App to that SHA-tagged image. The app’s ingress sends requests on port 5001 to the serving container. The initial app setup is described in `az_setup.md`; subsequent pushes to `main` trigger the pipeline update.


### Endpoints

The examples below use the deployed Azure URL from the repository. To call a local container, replace that URL with `http://localhost:5001`.


#### 1. Health check

```bash
curl -i https://mlops-itu-jtk.blackmoss-d80ae7ed.germanywestcentral.azurecontainerapps.io/health
```

When the MLflow scoring server is ready, `/health` returns HTTP 200 with `{"status":"ok"}`. While it loads, it returns HTTP 503 with `{"status":"loading"}`; if the scoring subprocess has stopped, it returns HTTP 503 with `{"status":"error"}`.

#### 2. Model version

```bash
curl -i https://mlops-itu-jtk.blackmoss-d80ae7ed.germanywestcentral.azurecontainerapps.io/version
```

`/version` reads `version.json` from the exported model and returns an object with `model_version` and `trained_at`. If that file is missing, it returns `{"model_version":"unknown","trained_at":null}`.

#### 3. Drift detection

```bash
curl -i https://mlops-itu-jtk.blackmoss-d80ae7ed.germanywestcentral.azurecontainerapps.io/drift
```

`/drift` compares recent inference confidences and predicted classes with the training baseline using KS tests. It returns whether drift was detected, the sample count, and the confidence and class-distribution test results.

#### 4. Inference for one image

Encode an image in base64. Replace `image.jpg` with the path to an image file:

```bash
base64 < image.jpg | tr -d '\n' > img.b64
```

Embed the base64-encoded image in the JSON request:

```bash
jq -n --rawfile img img.b64 '{instances: [$img]}' > payload.json
```

Send the JSON payload to `/invocations`:

```bash
curl -X POST https://mlops-itu-jtk.blackmoss-d80ae7ed.germanywestcentral.azurecontainerapps.io/invocations \
  -H "Content-Type: application/json" \
  -d @payload.json
```

The response is forwarded from MLflow. Its JSON has a `predictions` object containing arrays for `predictions`, `confidences` and `raw_outputs`, plus `num_samples`.

This design follows the plan’s preference for a small serving image and a live endpoint. The FastAPI wrapper adds `/health`, `/version`, and `/drift` alongside MLflow’s scoring service; using the scoring server alone would not provide those routes. Batch prediction and the training container as the serving image were rejected because the project needs an online endpoint and the training environment contains material the serving service does not need.

## Limitations and MLOps maturity level

- **Container base images:** The base images `ghcr.io/astral-sh/uv:python3.13-bookworm` (pipeline) and `ghcr.io/astral-sh/uv:python3.13-bookworm-slim` (serving image) use floating tags. While they specify the minor Python version, the exact version may still change over time, potentially limiting exact reproducibility.

- **Changes in pictures:** Currently, no checksum verification is performed for the pictures downloaded for training. Furthermore, if images cannot be downloaded, only a warning is issued. Consequently, the model may be trained on fewer images than expected without failing the training process.

- **Inference log reset:** The inference logs are reset every time a new model instance is deployed. This potentially limits the ability to detect model drift over time, as historical inference data is not retained across deployments.

- **Automated training and deployment:** Whenever new code changes are merged into `main`, a new model is automatically trained and deployed. While this provides a high degree of automation, it may not be desirable in environments where training is costly. Ideally, retraining should only be triggered by code changes that actually affect the model, rather than, for example, documentation changes. Additionally, the current pipeline does not check whether the newly trained model outperforms the previously deployed model before deployment. Instead, it only checks whether performance is sufficiently close to the reference results. `export.py` does compare the new model with the production model, but only when it is run directly on our own computers, and even then it exports the newly trained model (see Decision-10).

- **Azure setup:** The Azure setup described in `az_setup.md` is cumbersome, particularly the configuration of federated credentials for OIDC authentication. This process could be simplified by providing a script that automates the setup and accepts the required configuration parameters.

- **Testing of deployment code:** Changes to the deployment code must currently be tested manually, since deployment only takes place after changes have been merged into `main`. This could be addressed by automatically deploying the current model to a dedicated testing endpoint for every pull request and running automated integration tests against that endpoint before merging.

- **Reference results:** The current tests only verify whether accuracy and AUC fall within predefined ranges. The full confusion matrix is not compared against the reference results. Consequently, qualitative differences in model predictions may go unnoticed. Changes in the distribution of confidence values may also remain undetected.

- **Model quality:** At the thresholds it uses, the reference run labels every test picture as defective, and our model stays within 0.02 of it, so the model test mainly checks that the pipeline still works, not that the predictions are useful (see Decision-14).

**MLOps Maturity Level (0–2)**

*Reference: [w09] – "PDF version of GitHub Pages", pp. 21–28. on LearnIT*

Due to the aforementioned limitations, we cannot assign the project a maturity level of 2. Achieving this level would likely require more robust integration checks beyond verifying that model accuracy and AUC approximately match the reference results. In particular, persistent inference logs and automated integration testing of the deployment code would be beneficial. The latter could be implemented by hosting the model on a dedicated testing endpoint and automatically executing integration tests against it before changes are merged into `main`.

For now, we consider the project to qualify for **MLOps maturity level 1**. Testing, training, deployment, and retraining are performed fully automatically, subject to the limitations described above, and the overall process is reasonably reproducible.