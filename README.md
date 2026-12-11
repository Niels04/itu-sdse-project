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
