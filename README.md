# ITU BDS MLOPS'26 - Project (V2)

## Task Description

The task description that this repository aims to live up to can be found [here.](task.md)

## Setup Guide

Follow these steps to clone, set up, and run the project locally:

1. **Clone the repository:**
   ```bash
   git clone git@github.com:Niels04/itu-sdse-project.git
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
   This command executes the pipeline, which automatically:
   * Pulls data from DVC
   * Trains the model
   * Conducts unit tests
   * Packages the model into a Docker container and saves it locally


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
base64 < YOUR_IMAGE.jpg | tr -d '\n' > img.b64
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

The repository follows the Cookiecutter Data Science layout (see [Decision-06](docs/decision_log.md)). All choices and their trade-offs are in the [decision log](docs/decision_log.md).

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
│       ├── train.py            training, evaluation and logging to MLflow
│       └── export.py           picks the model to serve and exports it to models/model
├── pipeline.go                 the Dagger pipeline: unit tests, data, train, export, model test; on main also publish and deploy
├── pipeline_test.go            Go unit tests for the pipeline's helper functions
├── pyproject.toml, uv.lock     the locked Python environment
├── az_setup.md                 one-time Azure setup
└── task.md                     the teachers' task description
```

A run also creates `models/model/`, `artifacts/` and `mlflow-state/`. They are not in Git.

## Pipeline
<maia fills this in>

## Serving
<luca fills this in>

## Limitations
<Nielson fills this in>
