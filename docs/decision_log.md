# Decision log

One entry per decision. New entries are added at the bottom.

Meeting-01 to Meeting-03 record decisions made at our group meetings. Decision-04 to Decision-18 record the choices in our work plan (the table "Choices and rejected alternatives"; the plan is kept outside this repository), which the group agreed on once and which stayed stable. Decision-19 records how the model is served, which the table did not cover. Each choice is the simplest option that meets the task (KISS), and each names the trade-off we accept. The date is when the choice entered the plan or was changed; these entries were written down here on 10 December.

## Meeting-01: One shared repository

**Status:** Accepted · **Date:** 2026-11-05\
**Context:** Four people hand in one repository with its full history.\
**Decision:** Everyone works in Nielson's fork (Niels04). Changes go through a pull request with one approval, and the reviewer merges with a merge commit.\
**Consequences:** Tasks must be divided, and each PR is reviewed by another group member, as a rule a fixed reviewer named in our work plan. We coordinate the project and its progress in person on Thursdays when we can (a room is booked 10:00–14:00) and online on Discord.

## Meeting-02: Host the model on Azure instead of DigitalOcean

**Status:** Accepted · **Date:** 2026-11-19\
**Context:** The teachers moved the course hosting from DigitalOcean to Azure (upstream #94, merged here as #15). The DigitalOcean app spec no longer matched our deployment.\
**Decision:** We deploy the serving image from GHCR to Azure Container Apps, using `infra/azure/app.yaml` and `az_setup.md`. The DigitalOcean spec (`infra/digitalocean/app.yaml`) is removed.\
**Consequences:** Azure needs a GHCR token to pull the image (#18). The deploy step must run `az containerapp update` with the new image tag, and `PROD_ENDPOINT` in `serve.py` and `export.py` must point to the Azure URL once the app is running.

## Meeting-03: Conventional Commits

**Status:** Accepted · **Date:** 2026-11-26\
**Context:** Our commit history mixed styles ("Test/go test", "added ...", "ci: ..."), and semantic commit messages are part of the teachers' assessment criteria.\
**Decision:** Commit messages and PR titles follow Conventional Commits: `<type>: <short description>` in imperative, lowercase, no period. Types: feat, fix, docs, ci, test, refactor, chore.\
**Consequences:** The PR title becomes the merge commit on main, so the reviewer checks the title before merging. We also used `style`, a common type for formatting-only changes, once (`gofmt` on `pipeline.go`, 7 December). We did not always keep the rule: #23 was merged with its old title, one commit uses `doc`, and six PR titles from December are in the past tense ("added ...").

## Decision-04: GitHub Flow with a protected main

**Status:** Accepted · **Date:** 2026-11-12\
**Context:** Four people work in parallel, and every change should be reviewed.\
**Decision:** One short branch per task, named `<type>/<topic>` (e.g. `ci/deploy`), and a pull request into a protected main that needs one approval. Merged branches are deleted automatically (a repository setting).\
**Rejected:** Gitflow (too heavy for four people); pushing straight to main without a pull request (no review).\
**Consequences:** Main must work after every merge.

## Decision-05: Merge commits with the PR title as the message

**Status:** Accepted · **Date:** 2026-11-12\
**Context:** The history of main is part of our submission, and the teachers and the external examiner read it.\
**Decision:** PRs are merged with a merge commit whose message is the PR title, so the PR's own small commits stay visible on main.\
**Rejected:** Squash merging (turns a PR into one commit and hides the steps).\
**Consequences:** More commits on main, and the reviewer checks the PR title before merging (Meeting-03).

## Decision-06: Cookiecutter Data Science structure without the generated code

**Status:** Accepted · **Date:** 2026-11-12\
**Context:** The teachers' repository already has the standard data/, docs/ and notebooks/ folders, but the code lives only in two notebooks.\
**Decision:** We follow the Cookiecutter Data Science template for the rest: our own Python package `vial_classifier/` (#5), with the template's module names where they fit (`config.py`, `dataset.py`, `features.py`, `modeling/train.py`) and our own names for the rest, without its generated code.\
**Rejected:** A structure of our own; the full template (adds code and libraries we don't use).\
**Consequences:** We write the modules ourselves, one small PR at a time.

## Decision-07: uv with pyproject.toml and uv.lock

**Status:** Accepted · **Date:** 2026-11-12, exact versions 2026-12-01\
**Context:** Everyone, CI and the serving image must install the same packages, and the teachers require exact versions (1 Dec).\
**Decision:** uv manages Python and the packages. The teachers' exact versions are copied into `pyproject.toml`, and every package, including the ones they depend on, is locked in `uv.lock` (#6, #27).\
**Rejected:** pip and requirements.txt as our install method (pins only the packages we list, not the whole dependency tree; the course's Dagger example uses uv).\
**Consequences:** Every install gets exactly the same package versions, so nothing changes unexpectedly; only the base images, which use floating tags, can still change. Any version change means a new uv.lock in a PR, and team members used to pip have to install and learn uv.

## Decision-08: DVC with import-url for the metadata

**Status:** Accepted · **Date:** 2026-11-12\
**Context:** The data must be the same in every run, and DVC is already set up in the teachers' repository.\
**Decision:** `dvc pull` restores the metadata files from the DVC cache committed to the repository and checks them against their md5 fingerprint. The import is frozen, so DVC never asks the source again.\
**Rejected:** Git LFS, an open-source extension to Git for large files (DVC was already set up and is taught in the course).\
**Consequences:** New data needs a manual `dvc update`. The md5 covers only the list of pictures and their labels. The pictures themselves (training and test) are downloaded in every run without a checksum, so a picture could change on the server without us noticing, as long as its file name stays the same; only the model test would catch it, and only if accuracy or ROC AUC moved by more than 0.02 (Decision-14). A picture that fails to download is skipped with a warning, so a run can train on fewer pictures and still pass. We chose not to add a retry for failed downloads; the README lists the problem under Limitations.

## Decision-09: The model is versioned by the workflow artifact and the SHA-tagged image

**Status:** Accepted · **Date:** 2026-11-12\
**Context:** We must know which model is running and which code made it, and we have no DVC remote (shared storage) for models.\
**Decision:** Every CI run, on pull requests and on main, uploads the trained model as a workflow artifact in GitHub Actions (#22). Every run on main also pushes the serving image, with the model inside, to GHCR, tagged with the commit SHA (#19, #32).\
**Rejected:** A DVC remote for models (needs our own storage and access keys).\
**Consequences:** The SHA links the running model to its code, and older images stay on GHCR, so we can roll back to an earlier commit. Artifacts are deleted after 90 days, and there is no shared place to compare the results of models across runs (Decision-10).

## Decision-10: MLflow with a local SQLite file

**Status:** Accepted · **Date:** 2026-11-12\
**Context:** The notebooks log training runs with MLflow and use its model registry to pick the model to export.\
**Decision:** MLflow writes to a local SQLite file in `mlflow-state/`; no MLflow server runs.\
**Rejected:** An MLflow server with a database (must be hosted and kept running all the time); DVC experiments (the notebooks already use MLflow).\
**Consequences:** The runs are only kept when the notebooks, `train.py` or `export.py` are run directly on our own computers. A pipeline run, locally or in CI, keeps `mlflow-state/` inside its container, so it always finds an empty registry (no earlier model), and the new model always wins. `export.py` already compares the new model with the one in production, but since #29 it exports the version with the `best` alias, which `train.py` gives to every new model, so that a new model is exported even when its score ties with production. A comparison that decides which model is deployed would need both a persistent store, an MLflow server that CI can reach, and an export of the Production version. `train.py` gets its MLflow address from `config.py`, but `export.py` sets its own, so both would have to point to that server.

## Decision-11: The pipeline is a plain Go program, pipeline.go

**Status:** Accepted · **Date:** 2026-11-12\
**Context:** A Dagger pipeline written in Go is required, and the course teaches it as a plain Go program in the project root.\
**Decision:** `pipeline.go` defines each step (unit tests, data, training, export, model test, publish, deploy) as a small Go function, and Dagger runs the steps one after another in containers.\
**Rejected:** GitHub Actions without Dagger (the course requires a Dagger pipeline); Dagger Functions, Dagger's module system for reusable pipeline parts (more than this project needs).\
**Consequences:** Because the steps run in containers, the pipeline behaves the same on our own computers as in CI. All steps live in one file, so PRs that change steps at the same time can conflict (as #30 did after #32).

## Decision-12: One CI workflow, ci.yml

**Status:** Accepted · **Date:** 2026-11-12\
**Context:** GitHub Actions starts every workflow file in `.github/workflows/` on its own triggers (events such as a pull request or a push), so more files mean more runs.\
**Decision:** One CI workflow, `ci.yml`, tells GitHub when to run: on pull requests, on pushes to main and by hand (#16). It runs the Go tests and then starts `pipeline.go`. The teachers' old workflow files were removed (#4).\
**Rejected:** One workflow per task (more runs, and the same setup repeated in every file).\
**Consequences:** Every PR trains the model, so a run takes a few minutes and sometimes fails on a network error (a re-run fixes it). That is fine at this size; with a longer training we would do the full training only on main. Retraining has its own scheduled workflow (Decision-17).

## Decision-13: Walking skeleton first, then modules

**Status:** Accepted · **Date:** 2026-11-12\
**Context:** Building the pipeline and splitting the code into modules are two big changes.\
**Decision:** First a walking skeleton: the notebooks' code as a few scripts, run by a pipeline that grew one step at a time (Decision-11). Then the split into modules in small PRs, moving functions unchanged ("move, do not rewrite").\
**Rejected:** Splitting into modules first (with no pipeline yet to run the model test, mistakes in the split would only show up later, mixed up with errors in the new pipeline).\
**Consequences:** The pipeline already works when the split begins, and the model test runs on every split PR, so a failing test points to the split in that PR. The price is that the code stays in a few large scripts (`train.py`, `export.py`, `serve.py`) until the split in December, which moves the data, feature, model and drift code into their own modules (#31, #33, #39) but leaves `export.py` whole. The serving wrapper stays in `train.py`, where it is created and logged: moving it would only tidy the files, and because MLflow pickles it into the model, the move would change how the model is saved and would need a hand test of the serving image, which CI does not build on pull requests. We left it out due to time constraints before the hand-in.

## Decision-14: Go unit tests for the pipeline, reference-based tests for the model

**Status:** Accepted · **Date:** 2026-11-12, Go tests added 2026-11-24 (#13)\
**Context:** The course expects Go tests. CI already runs the whole pipeline on every PR, and the refactoring must not change what the model computes.\
**Decision:** Go: table-driven unit tests (one test runs through a table of inputs and expected results) for `imageRef` and `checkArtifact`, two small helper functions in `pipeline.go`. Python: unit tests for the data split and the model's output shape; a model test against a reference run from the teachers' notebooks (accuracy and ROC AUC within 0.02); and an inference test that sends the ten test pictures to the exported model and checks that it answers with valid predictions.\
**Rejected:** Python tests only; a Go test that runs the whole pipeline (it would repeat CI); aiming for high test coverage (time better spent on the pipeline).\
**Consequences:** The Go tests only cover small pieces of logic, so a broken pipeline shows up in CI, not in `go test`. The newer helpers that read the commit SHA and fetch the Azure login token are only tested in practice, when the pipeline runs on main. The reference run is a starting point for the refactoring, not a quality target. It was recorded again on 15 December with two DataLoader workers, as the teachers asked on 8 December (#48), so that our model matches the one the course dashboard checks against. We chose not to add tests for the serving wrapper and the drift functions: the Go tests, the unit tests, the model test and the inference test already meet the task's requirement for tests, and we spent the time on documentation instead.

## Decision-15: Deploy to Azure Container Apps from a Dagger step, with OIDC login

**Status:** Accepted · **Date:** 2026-11-19, login changed 2026-12-07\
**Context:** The teachers moved hosting to Azure (Meeting-02), and their architecture diagram puts the deploy inside the Dagger pipeline.\
**Decision:** The Azure app was created once by hand with `az_setup.md`. After that, on main, Dagger builds the serving image, pushes it to GHCR with the commit SHA as its tag (#32), and tells Azure to run it with `az containerapp update` (#30). The pipeline logs in to Azure with a short-lived token from GitHub (OIDC) instead of a password.\
**Rejected:** Deploying by hand (easy to forget, and no record of who deployed which version); a deploy job outside Dagger (the teachers' diagram puts it inside); the `latest` tag (does not say which model runs); a stored client secret (a password that could leak).\
**Consequences:** GitHub stores no password for Azure, but Azure must be set up to trust exactly this repository and branch. Azure itself holds a read-only GHCR token to pull the image; it is a classic token, so it can read every package the owner has access to, not only ours. Publish and deploy only run on main, so they are first tested after the merge.

## Decision-16: Drift monitoring with KS tests against a training baseline

**Status:** Accepted · **Date:** 2026-11-12\
**Context:** Drift means that what the model sees in use has moved away from what it was trained on. Notebook 2 checks for it by comparing new predictions with statistics saved during training (the baseline).\
**Decision:** The `/drift` endpoint takes the predictions from the last seven days and compares their confidence and predicted classes with the baseline, using Kolmogorov–Smirnov (KS) tests, which check whether two sets of numbers follow the same distribution. It reports drift if a p-value is below 0.05 (the difference is unlikely to be chance) or the mean confidence moves by more than 0.1. The seven days, the 0.05 and the 0.1 are set in `config.py`.\
**Rejected:** A monitoring tool such as Evidently (a new tool; the notebook already has the KS tests).\
**Consequences:** We have no true labels for new pictures, so `/drift` shows that the predictions have changed, not whether they are wrong. Since #38, the class test compares the predicted classes with the model's own predictions on the validation set; before, it compared them with the true classes and reported drift when nothing had changed. The course dashboard sends the same test picture again and again, so the confidence test reports drift, because one repeated picture does not look like the varied validation set. The baseline is stored as summary numbers, and `/drift` draws random samples from them for the KS tests, so two calls on the same log can give slightly different p-values. The log of predictions lives in the running container, not in the image, so it starts again with every deploy or restart, and `/drift` only sees traffic since then.

## Decision-17: Retraining by a scheduled workflow that asks /drift

**Status:** Accepted · **Date:** 2026-11-12, implemented 2026-12-11 (#40)\
**Context:** Notebook 2 asks for retraining when drift is found, and the serving API on Azure should not hold a GitHub token (a key that can start workflows).\
**Decision:** `retrain.yml` runs every Monday and can be started by hand. It asks `/drift` on the Azure endpoint and, if drift is found, starts `ci.yml`, which retrains and redeploys. When started by hand, the option `force_retrain` starts `ci.yml` without drift, to test the wiring.\
**Rejected:** The serving API starts the workflow itself (it would need a GitHub token). A daily check (the drift window is seven days, and a retrain on the same data gives the same model).\
**Consequences:** Drift can go unnoticed for up to a week. The training data is frozen (Decision-08), so a retrain gives essentially the same model until new data has been added with `dvc update`. GitHub switches scheduled workflows off in a fork by default, so `retrain.yml` must be enabled under the Actions tab. If the endpoint does not answer, the check reads no drift and the run still passes.

## Decision-18: Release tags v0.1 and v1.0

**Status:** Accepted · **Date:** 2026-11-12, v0.1 set 2026-12-11 (merge of #38)\
**Context:** We need fixed points in the history to refer to at the exam. A tag is a fixed name on one commit.\
**Decision:** Tag v0.1 when the endpoint works on Azure (the first version that works end to end), and v1.0 on the commit we hand in. As usual, 0.x means still in progress and 1.0 the first finished version.\
**Rejected:** No tags (we would have to refer to commit hashes).\
**Consequences:** Anyone can check out exactly what we handed in with `git checkout v1.0`, but someone must remember to set the tags and push them (`git push origin v1.0`).

## Decision-19: Real-time serving with FastAPI in a slim Docker image

**Status:** Accepted · **Date:** 2026-11-12, image added 2026-12-03 (#29)\
**Context:** The task asks for a running endpoint, and notebook 2 puts a FastAPI app in front of MLflow's scoring server.\
**Decision:** `serve.py` starts MLflow's scoring server (MLflow's ready-made server that loads the model and answers requests) inside the container and puts a FastAPI app in front of it with `/health`, `/version`, `/invocations`, `/infer` and `/drift` (#17). The serving image uses a slim base image and installs only the runtime packages from `uv.lock`, without test and development tools (#29), except `nbconvert`, which #48 added as a runtime dependency for `capture_reference.sh`. Azure runs exactly one copy (`infra/azure/app.yaml`).\
**Rejected:** Batch prediction, where many pictures are scored at once on a schedule (the task asks for an endpoint); MLflow's scoring server alone (no `/drift` or `/version`); serving from the training container (larger, with test tools).\
**Consequences:** Training and serving install the same package versions from `uv.lock`. The prediction log lives inside the container (Decision-16), which only works because there is one copy: with more copies, each would keep its own log.
