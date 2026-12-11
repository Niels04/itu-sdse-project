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
<martin fills this in>

## Pipeline
<maia fills this in>

## Serving
<luca fills this in>

## Limitations
<Nielson fills this in>
