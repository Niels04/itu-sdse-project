# ITU BDS MLOPS'26 - Project (V2)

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

## Task

Based on the input provided (see below), fork the repository and restructure the code to adhere to the concepts and ideas you have seen throughout the course. The diagram below provides a detailed overview of the structure that the solution is expected to follow.

![Project architecture](./docs/project-architecture.png)

For the exam submission, we expect you to submit a pdf containing:
- the list of members of the group
- the link to the github.com public repository hosting your solution
  - following the above, there is *no need* to invite the teaching staff as collaborators

The repository linked in the submission should contain:

- A README.md file that describes the project
- GitHub automation workflow
- Dagger workflow (in Go)
- All history

## Inputs

You are given the following material:
- Python monoliths (see `notebooks` folder)
- Raw input data (pulled from the object store by the training notebook)
- Group login to https://sdse-event-engine-r5ih8.ondigitalocean.app/ for monitoring deployed model
- Azure Container Apps spec for the deployment (see `infra/azure/app.yaml` and `az_setup.md`)

## Outputs

- Your GitHub repository (including all history)
  - A README.md file that describes the project
  - GitHub automation workflow
  - Dagger workflow (in Go)
- Model artifacts produced by GitHub workflow
- Hosted endpoint in Azure
  - /health that returns {"status": "ok"}
  - /invocations that take binary image payload
  - /drift that returns model/data drift information

> **NOTE:**
> The Dagger workflow can be run locally or inside the GitHub workflow—both are viable options during development.
>
> The Dagger workflow can run locally and can also be made to produce outputs locally during development. But when wrapping the Dagger workflow in a GitHub workflow, the output is instead stored inside the GitHub runner (i.e. a virtual machine).
>
> Use the publicly available [`actions/upload-artifact`](https://github.com/actions/upload-artifact) to store the model artifact in the GitHub worklow pipeline.
>
> This model artifact can then be picked up by the [action provided](https://github.com/lasselundstenjensen/itu-sdse-project-model-validator), which will run some inference tests to ensure that the correct model was trained.

## How will we assess

Below, we provide information on how we will assess the submission clustered around several aspects. The groups are expected to be of size 4, and you're expected to use pull requests and tests.

### Versioning

- Use of Git (semantic commit messages, branches, branch longevity, commit frequency/size)
- Management of data and artifacts
- Use of pull requests

### Programming

- Decomposition of Python notebook
- Adherance to standard data science MLOps project structure
- Presence of tests

### Workflow automation

- Presence of a workflow that trains the model
- Presence of a workflow that tests the model
- Structure of Dagger workflow
- Orchestration of Dagger workflow through GitHub workflow

### Documentation (README.md)

- Description of project structure
- How to run the code and generate the model artifact

## Questions

If you have any questions about the information shared here, please feel free to post them on Learnit. Answers to private emails on this topic will also be shared on Learnit, along with the original email content, so that everyone has access to the same information.
