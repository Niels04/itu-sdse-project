# Decision log

One entry per decision. Newest at the bottom.

Decision-04 to Decision-18 record the choices in our work plan (the table "Choices and rejected alternatives"), which the group agreed on. The date is when the choice entered the plan or was changed; the entries were written down here on 8 December.

## Meeting-01: One shared repository
Status: Accepted · Date: 2026-11-05
Context: Four people hand in one repository with its full history.
Decision: Everyone works in Nielson's fork (Niels04). Changes go through a pull request with one approval, and the reviewer merges with a merge commit.
Consequences: Tasks must be divided, and everyone reviews each other.
We meet every Thursday from 10:00. The room is booked every Thursday 10:00–14:00.

## Meeting-02: Host the model on Azure instead of DigitalOcean
Status: Accepted · Date: 2026-11-19
Context: The teachers moved the course hosting from DigitalOcean to Azure (upstream #94, merged here as #15). The DigitalOcean app spec no longer matched our deployment.
Decision: We deploy the serving image from GHCR to Azure Container Apps, using `infra/azure/app.yaml` and `az_setup.md`. The DigitalOcean spec (`infra/digitalocean/app.yaml`) is removed.
Consequences: Azure needs a GHCR token to pull the image (#18). The deploy step must run `az containerapp update` with the new image tag, and `PROD_ENDPOINT` in `serve.py` and `export.py` must point to the Azure URL once the app is running.

## Meeting-03: Conventional Commits
Status: Accepted · Date: 2026-11-26
Context: Our commit history mixed styles ("Test/go test", "added ...", "ci: ..."), and the assessment looks at semantic commit messages.
Decision: Commit messages and PR titles follow Conventional Commits: `<type>: <short description>` in imperative, lowercase, no period. Types: feat, fix, docs, ci, test, refactor, chore.
Consequences: The PR title becomes the merge commit on main, so the reviewer checks the title before merging.

## Decision-04: GitHub Flow with a protected main
Status: Accepted · Date: 2026-11-12
Context: Four people work in parallel, and every change should be reviewed.
Decision: One short branch per task and a pull request into a protected main that needs one approval.
Rejected: Gitflow (too heavy for four people); committing straight to main (skips review).
Consequences: Main must work after every merge, and stages that only run on main are first tested after the merge.

## Decision-05: Merge commits with the PR title as the message
Status: Accepted · Date: 2026-11-12
Context: The assessment reads the history of main.
Decision: PRs are merged with a merge commit that uses the PR title, so the small commits stay visible.
Rejected: Squash merging (hides the steps).
Consequences: A busier history, and the reviewer checks the PR title before merging (Meeting-03).

## Decision-06: Cookiecutter Data Science structure without the code scaffold
Status: Accepted · Date: 2026-11-12
Context: The notebooks must become a project with a standard structure.
Decision: The Cookiecutter Data Science layout (#5) with our own package `vial_classifier/`.
Rejected: A hand-made structure; the full template (adds code and libraries we don't use).
Consequences: We create the modules ourselves, one small PR at a time.

## Decision-07: uv with pyproject.toml and uv.lock
Status: Accepted · Date: 2026-11-12, exact versions 2026-12-01
Context: Everyone, CI and the image must install the same packages; the teachers require exact versions (1 Dec).
Decision: uv with pinned versions in `pyproject.toml` and a lock file (#6, #27).
Rejected: pip and requirements.txt.
Consequences: One more tool to learn; a version change is a deliberate PR.

## Decision-08: DVC with import-url for the metadata
Status: Accepted · Date: 2026-11-12
Context: The data must be the same in every run, and DVC is already set up in the teachers' repository.
Decision: `dvc pull` fetches the metadata, locked to one version (md5) by a frozen import.
Rejected: Git LFS.
Consequences: New data needs a manual `dvc update`, and the images themselves have no checksum.

## Decision-09: The model is versioned by the workflow artifact and the SHA-tagged image
Status: Accepted · Date: 2026-11-12
Context: We must know which model runs and which code made it, and we have no DVC remote.
Decision: CI uploads the model as an artifact (#22), and main pushes the image tagged with the commit SHA (#19, #32).
Rejected: A DVC remote for models.
Consequences: Artifacts expire after 90 days, and we cannot compare models across runs.

## Decision-10: MLflow with a local SQLite file
Status: Accepted · Date: 2026-11-12
Context: The notebooks use MLflow runs and its model registry to pick the model to export.
Decision: MLflow logs to a SQLite file in `mlflow-state/`; no server runs.
Rejected: An MLflow server; DVC experiments.
Consequences: In CI the runs disappear with the runner, so a new model cannot be compared with the running one.

## Decision-11: The pipeline is a plain Go program, pipeline.go
Status: Accepted · Date: 2026-11-12
Context: A Dagger pipeline in Go is required, and the course teaches it as a plain Go program.
Decision: `pipeline.go` runs each stage as a small function in a container.
Rejected: GitHub Actions without Dagger; Dagger Functions.
Consequences: It runs the same locally and in CI, but stage PRs touch one file and can conflict.

## Decision-12: One workflow, ci.yml
Status: Accepted · Date: 2026-11-12
Context: Every workflow file starts its own runs.
Decision: One workflow, `ci.yml`, runs the Go tests and the pipeline on PRs, on main and by hand (#16).
Rejected: One workflow per task.
Consequences: Every PR trains the model, so a run takes minutes and can hit network errors.

## Decision-13: Walking skeleton first, then modules
Status: Accepted · Date: 2026-11-12
Context: Building the pipeline and splitting the code are two big changes.
Decision: First the thinnest version that works end to end, then the module split, one module per PR ("move, do not rewrite").
Rejected: Splitting into modules first.
Consequences: Errors are easy to locate, but the code stays untidy until week 5.

## Decision-14: Go tests for the pipeline, reference-based tests for the model
Status: Accepted · Date: 2026-11-12, Go tests added 2026-11-24 (#13)
Context: The course expects Go tests, and the refactoring must not change the results.
Decision: Table-driven Go tests for `imageRef` and `checkArtifact`, a model test against reference results (tolerance 0.02), and a few unit tests.
Rejected: Python tests only; high coverage; a Go test of the whole pipeline.
Consequences: The pipeline as a whole is only tested by CI, and the reference is a zero point, not a quality target.

## Decision-15: Deploy to Azure Container Apps from a Dagger stage, with OIDC login
Status: Accepted · Date: 2026-11-19, login changed 2026-12-07
Context: The teachers moved hosting to Azure (Meeting-02), and their diagram puts the deploy inside Dagger.
Decision: On main, Dagger publishes the image with its SHA tag (#32) and runs `az containerapp update` (#30), logged in with OIDC.
Rejected: Deploying by hand; a deploy job outside Dagger; the `latest` tag; a stored client secret.
Consequences: No Azure password is stored, but publish and deploy are first tested after the merge.

## Decision-16: Drift monitoring with KS tests against a training baseline
Status: Accepted · Date: 2026-11-12
Context: Notebook 2 compares predictions with statistics from training.
Decision: `/drift` runs Kolmogorov–Smirnov tests against the training baseline.
Rejected: A monitoring tool such as Evidently.
Consequences: Without true labels, it shows that predictions shift, not that accuracy drops.

## Decision-17: Retraining by a scheduled workflow that asks /drift
Status: Accepted · Date: 2026-11-12
Context: Notebook 2 asks for retraining, and the server should not hold a GitHub token.
Decision: `retrain.yml` asks `/drift` on a schedule and starts `ci.yml` if drift is found.
Rejected: The server calls GitHub itself.
Consequences: Drift can go unnoticed until the next scheduled check.

## Decision-18: Release tags v0.1 and v1.0
Status: Accepted · Date: 2026-11-12
Context: We need fixed points to refer to at the exam.
Decision: Tag v0.1 when the endpoint works, and v1.0 on the commit we hand in.
Rejected: No tags.
Consequences: Someone must remember to set them.
