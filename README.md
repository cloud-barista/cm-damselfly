# Computing Infrastructure Migration Model

This repository provides computing infrastructure migration features.
This is a sub-system of [Cloud-Barista platform](https://cloud-barista.github.io/technology/), and intended to deploy a multi-cloud infra as a target computing infrastructure.

## Overview

The Cloud Computing Infrastructure Migration Model Framework (codename: cm-damselfly) manages the **migration user models** used across the Cloud-Migrator subsystems.
It stores and serves the models through a REST API, and supports:

- **Infra migration models** (on-premise / cloud), defined by [cm-beetle/imdl](https://github.com/cloud-barista/cm-beetle/tree/main/imdl)
- **Software migration models** (source / planning: `SourceGroupSoftwareProperty`, target: `TargetGroupSoftwareProperty`), defined by [cm-grasshopper/smdl](https://github.com/cloud-barista/cm-grasshopper/tree/main/smdl)
- **RDBMS migration models** (source / planning: `SourceRDBMS`, target: `RecommendedRDBMS`), defined by [cm-beetle/imdl/rdbms-model](https://github.com/cloud-barista/cm-beetle/tree/main/imdl/rdbms-model)
- **Object storage migration models** (source / planning: `SourceObjectStorage`, target: `RecommendedObjectStorage`), defined by [cm-beetle/imdl/storage-model](https://github.com/cloud-barista/cm-beetle/tree/main/imdl/storage-model)
- **Model stages** : `source` → `planning` → `target`
- **Model version management** : create and validate models against the tagged versions of the model definitions, up to the version built into CM-Damselfly
- **Migration lineage** : track which models were derived from which (source → planning → target)

## Key features

### Model stages
Every migration user model belongs to one of the three stages, given by the `modelStage` query parameter.

| Stage | Description |
| :---- | :---------- |
| `source` | Model of the source (e.g. on-premise) computing environment |
| `planning` | Intermediate model being designed/recommended for migration |
| `target` | Final model of the target cloud environment |

### Terms
| Term | Values | Description |
| :--- | :----- | :---------- |
| `modelStage` | `source`, `planning`, `target` | Stage of the model (see above) |
| `category` | `infra`, `software`, `rdbms`, `objectStorage` | Category of the model. It is included in the responses, and is the filter of `GET /model` |
| `modelType` (response) | `OnPremiseModel`, `CloudModel`, `SoftwareModel`, `RDBMSModel`, `ObjectStorageModel` | Type of the model body. The `infra` category has `OnPremiseModel` and `CloudModel` |
| `modelType` (query of `/infra-model`) | `onprem`, `cloud` | Selects `OnPremiseModel` or `CloudModel` of the `infra` category |

**_NOTE :_** The lineage documents of cm-beetle call `modelStage` and `userModelName` of CM-Damselfly `modelType` and `name`, respectively.

### Model version management
- `GET /damselfly/model/version` returns the tagged versions of the migration models supported by CM-Damselfly.
  - The supported versions are the tags up to the cm-beetle/imdl and cm-grasshopper/smdl versions in `go.mod` (i.e. built into CM-Damselfly). A newer tag is not supported until CM-Damselfly is updated with it, so "the latest tag" below means the version in `go.mod`.
  - `onpremModelVersion` / `cloudModelVersion` : the `imdl/vX.Y.Z` tags of cm-beetle
  - `softwareModelVersion` : the `smdl/vX.Y.Z` tags of cm-grasshopper
  - `rdbmsModelVersion` : the `imdl/vX.Y.Z` tags of cm-beetle which have the RDBMS model (`rdbms-model`, `v0.1.13` or later)
  - `objectStorageModelVersion` : the `imdl/vX.Y.Z` tags of cm-beetle which have the object storage model (`storage-model`, `v0.1.3` or later)
- When creating a model, the model version can be selected by the query parameter `modelVersion` (infra model), `softwareModelVersion` (software model), `rdbmsModelVersion` (RDBMS model) or `objectStorageModelVersion` (object storage model). If omitted, the latest tag is used.
  - `POST /damselfly/infra-model` no longer accepts the former query parameters `onpremModelVersion` and `cloudModelVersion` (`400`). The fields of the same names in the responses are unchanged.
- The model body is validated against (and stored in the form of) the struct of the selected tagged version. The Go source of that version is downloaded and parsed at runtime ([pkg/modelschema](pkg/modelschema)), so that the models of older tagged versions can be validated in their own form.
- On update, the stored model version is preserved and the body is validated against that version.
- `GET /damselfly/infra-model/{id}/convert?modelType=onprem&modelVersion=v0.1.19` returns a stored infra model converted to the struct of a newer version, for backward compatibility. If `modelVersion` is omitted, the latest tag is used. The stored model is not changed.
  - **Only the conversion to the same or a newer version is allowed.**
  - A cloud model cannot be converted to a version older than `v0.1.2`, and a model whose stored version is not a tag cannot be converted (`400`).
  - The `conversion` field of the response shows `originVersion` (the stored version), `currentVersion` (the version of the returned model), `converted`, `droppedFields` (the fields which the requested version does not have) and `warnings` (what could not be converted as it was).
  - `v0.1.22`: `targetInfra.postCommands` of a cloud model is converted to `targetInfra.postScript.phases`. `postCommandAsync` (now the `postScriptAsync` query parameter of the infra creation) and `installMonAgent` were removed, so they are dropped, with a warning if they were `true` / `yes`.
- `GET /damselfly/software-model/{id}/convert?modelStage=source&modelVersion=v0.1.4` returns a stored software model converted to the struct of a newer version in the same way. If `modelVersion` is omitted, the latest tag is used. The stored model is not changed.
  - **Only the conversion to the same or a newer version is allowed**, and a model whose stored version is not a tag cannot be converted (`400`).
  - The fields which the requested version does not have are removed and listed in `droppedFields` of the `conversion` field. If a value does not match the type of its field in the requested version (e.g. the free-form Kubernetes `resources` before `v0.1.4`), the model is not converted (`400`).
  - A planning model stored in the former target structure (`targetSoftwareModel`, before `v0.6.6`) cannot be converted (`400`). Update it with `sourceSoftwareModel` first.
- `GET /damselfly/rdbms-model/{id}/convert?modelStage=source&rdbmsModelVersion=v0.1.20` returns a stored RDBMS model converted to the struct of a newer version in the same way. If `rdbmsModelVersion` is omitted, the latest tag is used. The stored model is not changed.
  - **Only the conversion to the same or a newer version is allowed**, and a model whose stored version is not a tag with the RDBMS model (`v0.1.13` or later) cannot be converted (`400`).
  - `v0.1.14`: the instances of a source/planning model (`sourceRDBMSModel`) are restructured into `dbNode` and `dbEngine` (`instanceName` → `displayName`, `databases` → `innerDatabases`). `vcpu`, `memoryMb` and `storageSizeGb` are converted as estimates and reported in `warnings`, and the fields without a counterpart (e.g. `highAvailability`) are dropped.
  - `v0.1.18`: `characterSet` of the target databases (`targetRDBMSModel`, removed in `v0.1.17`) is converted to `charset`.
- `GET /damselfly/object-storage-model/{id}/convert?modelStage=source&objectStorageModelVersion=v0.1.20` returns a stored object storage model converted to the struct of a newer version in the same way. If `objectStorageModelVersion` is omitted, the latest tag is used. The stored model is not changed.
  - **Only the conversion to the same or a newer version is allowed**, and a model whose stored version is not a tag with the object storage model (`v0.1.3` or later) cannot be converted (`400`).
  - `v0.1.6`: `nameSeed` of a target model (`targetObjectStorageModel`) was removed. It is reported in `droppedFields` (and in `warnings` if it has a value); give it as the `nameSeed` query parameter of the cm-beetle object storage migration API instead.
  - `v0.1.11`: a source/planning model (`sourceObjectStorageModel`), which described a single bucket (`bucketName`, `versioningEnabled`, ...), is converted to a group of buckets: the bucket fields are moved into `sourceObjectStorages[0]`.
- Swagger UI lists an API definition per tagged version (`imdl/{version}/doc.json`, `smdl/{version}/doc.json`) in the **Select a definition** drop-down, so that the request body schema of each version can be checked. The `imdl/{version}/doc.json` definitions also show the RDBMS model (`v0.1.13` or later) and the object storage model (`v0.1.3` or later) of that version.
  - Only the request body schemas (and the default model versions) follow the selected version. The response schemas show the struct of the version built into CM-Damselfly in every definition.

> [!NOTE]
> The tagged versions and their source code are fetched from GitHub (`api.github.com`) and the Go module proxy (`proxy.golang.org`, or the proxies in `GOPROXY`). CM-Damselfly needs outbound internet access to use the model version features. Fetched results are cached in memory.

### Migration lineage
The models derived from one another are linked by the `lineage` field (`sourceGroupId`, `sourceModelId`, `planningModelId`, `targetModelId`).
(Refer to [Damselfly model metadata - lineage](https://github.com/cloud-barista/cm-beetle/blob/main/docs/announcements/damselfly-model-metadata-lineage.md))

- On create/update, give `parentId` (the ID of a model of the same category — infra, software, RDBMS or object storage — in the previous stage) to derive the upstream lineage fields from the parent. `lineage` can also be given explicitly.
- The lineage field of the model's own stage (e.g. `planningModelId` of a planning model) is set by the server.
- The list APIs can get the models of multiple stages at once by commas (e.g. `modelStage=source,planning`).
- The list APIs can be filtered by `sourceGroupId`, `sourceModelId`, `planningModelId` and `targetModelId` to find all the models derived from a model.
- A model referred to by the lineage of other models cannot be deleted (409 Conflict) unless `force=true`, and its stage cannot be changed.

## REST API overview

All APIs are served under `http://localhost:8088/damselfly` with basic auth (default: `default` / `default`).

### Migration user models (unified APIs)

| Method | Path | Description |
| :----- | :--- | :---------- |
| GET | `/model/version` | Get all tagged versions of the migration models |
| GET | `/model` | Get migration user models of all categories (filters: `modelStage`, `category=infra\|software\|rdbms\|objectStorage`, lineage) |
| GET / POST | `/infra-model` | List / create infra models (`modelType=onprem\|cloud`, `modelStage`) |
| GET / PUT / DELETE | `/infra-model/{id}` | Get / update / delete an infra model |
| GET | `/infra-model/{id}/convert` | Get an infra model converted to a newer model version (`modelType=onprem\|cloud`, `modelVersion`) |
| GET / POST | `/software-model` | List / create software models (`modelStage`) |
| GET / PUT / DELETE | `/software-model/{id}` | Get / update / delete a software model |
| GET | `/software-model/{id}/convert` | Get a software model converted to a newer model version (`modelStage`, `modelVersion`) |
| GET / POST | `/rdbms-model` | List / create RDBMS models (`modelStage`, `rdbmsModelVersion`) |
| GET / PUT / DELETE | `/rdbms-model/{id}` | Get / update / delete an RDBMS model |
| GET | `/rdbms-model/{id}/convert` | Get an RDBMS model converted to a newer model version (`modelStage`, `rdbmsModelVersion`) |
| GET / POST | `/object-storage-model` | List / create object storage models (`modelStage`, `objectStorageModelVersion`) |
| GET / PUT / DELETE | `/object-storage-model/{id}` | Get / update / delete an object storage model |
| GET | `/object-storage-model/{id}/convert` | Get an object storage model converted to a newer model version (`modelStage`, `objectStorageModelVersion`) |

- **Response schema** : In the Swagger API definition, the responses of the infra model APIs (`GET`, `POST` and `PUT`) are documented as `InfraModelResp` (`InfraModelConvertResp` for `/infra-model/{id}/convert`), those of the software model APIs as `SoftwareModelResp` (`SoftwareModelConvertResp`), those of the RDBMS model APIs as `RDBMSModelResp` (`RDBMSModelConvertResp`), and those of the object storage model APIs as `ObjectStorageModelResp` (`ObjectStorageModelConvertResp`).
  - Both model fields are listed in the schema, but a response includes only the one matching the model: `onpremiseInfraModel` or `cloudInfraModel` (by `modelType`), and `sourceSoftwareModel` / `sourceRDBMSModel` / `sourceObjectStorageModel` (source/planning) or `targetSoftwareModel` / `targetRDBMSModel` / `targetObjectStorageModel` (target).
  - The schema shows the struct of the model version built into CM-Damselfly. A stored model follows the struct of its own model version.
  - cm-cicada builds the `response_schema` of its task components from this definition, so that a part of the results of these APIs can be passed to the next task in the workflow editor of cm-butterfly.

### Breaking changes
#### v0.6.6
- The legacy APIs were removed (`404`). Use the unified APIs above instead.

| Removed path | Use instead |
| :----------- | :---------- |
| `/onpremmodel` | `/infra-model?modelType=onprem&modelStage=...` |
| `/onpremmodel/{id}` | `/infra-model/{id}` (`modelType=onprem` is required for GET and PUT) |
| `/cloudmodel` | `/infra-model?modelType=cloud&modelStage=...` |
| `/cloudmodel/{id}` | `/infra-model/{id}` (`modelType=cloud` is required for GET and PUT) |
| `/softwaremodel/source` | `/software-model?modelStage=source` |
| `/softwaremodel/source/{id}` | `/software-model/{id}` (`modelStage=source` is required for GET and DELETE) |
| `/softwaremodel/target` | `/software-model?modelStage=target` |
| `/softwaremodel/target/{id}` | `/software-model/{id}` (`modelStage=target` is required for GET and DELETE) |

- `isTargetModel` is no longer stored in the models created or updated. Use `modelStage` instead. The models stored before are still read, and their stage is derived from `isTargetModel` if they have no `modelStage`.
- A planning software model now has `sourceSoftwareModel` (`SourceGroupSoftwareProperty`) instead of `targetSoftwareModel`, like the planning models of the other categories. It can be used as the input of the cm-grasshopper migration list API.
  - The planning software models stored with `targetSoftwareModel` can still be read and deleted, but their update requires `sourceSoftwareModel`, and they cannot be converted (`400`).
- `modelType` of the object storage models in the responses was changed from `objectStorageModel` to `ObjectStorageModel`, including the models stored before.

### System

| Method | Path | Description |
| :----- | :--- | :---------- |
| GET | `/readyz` | Check CM-Damselfly is ready |
| GET | `/httpVersion` | Check HTTP version of incoming request |

### Example : source → planning → target
```bash
# 1. Create a source (on-premise) infra model  ->  returns "id": "<SOURCE_ID>"
curl -u default:default -X POST -H "Content-Type: application/json" \
  "http://localhost:8088/damselfly/infra-model?modelType=onprem&modelStage=source" \
  -d '{ "userModelName": "my-source", "lineage": { "sourceGroupId": "sg-01" }, "onpremiseInfraModel": { ... } }'

# 2. Create a planning (cloud) infra model derived from the source model  ->  returns "id": "<PLANNING_ID>"
curl -u default:default -X POST -H "Content-Type: application/json" \
  "http://localhost:8088/damselfly/infra-model?modelType=cloud&modelStage=planning&modelVersion=v0.1.18" \
  -d '{ "userModelName": "my-plan", "parentId": "<SOURCE_ID>", "cloudInfraModel": { ... } }'

# 3. Create a target (cloud) infra model derived from the planning model
curl -u default:default -X POST -H "Content-Type: application/json" \
  "http://localhost:8088/damselfly/infra-model?modelType=cloud&modelStage=target" \
  -d '{ "userModelName": "my-target", "parentId": "<PLANNING_ID>", "cloudInfraModel": { ... } }'

# 4. Get all the models derived from the source model
curl -u default:default "http://localhost:8088/damselfly/model?sourceModelId=<SOURCE_ID>"
```

For software models, the source and planning models have `sourceSoftwareModel`, and the target model has `targetSoftwareModel`.
```bash
# 1. Create a source software model  ->  returns "id": "<SW_SOURCE_ID>"
curl -u default:default -X POST -H "Content-Type: application/json" \
  "http://localhost:8088/damselfly/software-model?modelStage=source" \
  -d '{ "userModelName": "my-sw-source", "lineage": { "sourceGroupId": "sg-01" }, "sourceSoftwareModel": { ... } }'

# 2. Create a planning software model derived from the source model  ->  returns "id": "<SW_PLANNING_ID>"
curl -u default:default -X POST -H "Content-Type: application/json" \
  "http://localhost:8088/damselfly/software-model?modelStage=planning" \
  -d '{ "userModelName": "my-sw-plan", "parentId": "<SW_SOURCE_ID>", "sourceSoftwareModel": { ... } }'

# 3. Get the migration list from cm-grasshopper ('POST /software/migration_list') with 'sourceSoftwareModel' of the planning model,
#    and create a target software model derived from the planning model
curl -u default:default -X POST -H "Content-Type: application/json" \
  "http://localhost:8088/damselfly/software-model?modelStage=target" \
  -d '{ "userModelName": "my-sw-target", "parentId": "<SW_PLANNING_ID>", "targetSoftwareModel": { ... } }'
```

## Recommended execution and development environment

- Operating system (OS):
    - Ubuntu 24.04
- Programming Language:
    - Go 1.26.2+ (for building from source code)
- Docker Container & Docker Compose:
    - Latest stable version
- API doc:
    - Swag v1.16.4

## How to run CM-Damselfly

### Configure build environment

1. Install dependencies

```bash
# Ensure that your system is up to date
sudo apt update -y

# Ensure that you have installed the dependencies,
# such as `ca-certificates`, `curl`, and `gnupg` packages.
sudo apt install make gcc git
```
2. Install Go

**_NOTE :_** Install the stable version of Go. For example, Go v1.26.2

```bash
# Set Go version
GO_VERSION=1.26.2

# Get Go archive
wget https://go.dev/dl/go${GO_VERSION}.linux-amd64.tar.gz

# Remove any previous Go installation and
# Extract the archive into /usr/local/
sudo rm -rf /usr/local/go && sudo tar -C /usr/local -xzf go${GO_VERSION}.linux-amd64.tar.gz

# Append /usr/local/go/bin to .bashrc
echo 'export PATH=$PATH:/usr/local/go/bin:$HOME/go/bin' >> ~/.bashrc
echo 'export GOPATH=$HOME/go' >> ~/.bashrc

# Apply the .bashrc changes
source ~/.bashrc

# Verify the installation
echo $GOPATH
go version

```

### Download the source code

```bash
# Clone CM-Damselfly repository
git clone https://github.com/cloud-barista/cm-damselfly.git ${HOME}/cm-damselfly
```

### Build and Run with docker compose
- Open ubuntu firewall TCP 8088 port on the system to access to the API(If need)
```bash
sudo ufw allow 8088/tcp
```

- Ensure that Docker and Docker Compose are installed on your system
```bash
docker --version
docker compose version
```

- Run CM-Damselfly container and related components
```bash
cd [DAMSELFLY_ROOT]
sudo docker compose up
```

- With the `-d` option runs the container in the background (in detached mode)
```bash
cd [DAMSELFLY_ROOT]
sudo docker compose up -d
```

- Build the current Damselfly source code into a container image
```bash
cd [DAMSELFLY_ROOT]
sudo docker compose up -d --build
```

- Stop CM-Damselfly
```bash
sudo docker compose down cm-damselfly
```

- The easiest way to run the container
```bash
cd [DAMSELFLY_ROOT]
sudo make compose-up
```

### Build and Run from source code
```bash
cd [DAMSELFLY_ROOT]

# (Optional) Regenerate the Swagger API docs
make swag

# Build and run the binary (with the environment variables in conf/setup.env)
make run
```
- Run `make help` to see the other targets (`build`, `prod`, `arm`, `lint`, `stop`, `clean`, `compose`, `compose-down`, etc.).

### Configuration
The configuration is set in [conf/config.yaml](conf/config.yaml) and can be overridden by the environment variables (see [conf/setup.env](conf/setup.env) and [docker-compose.yaml](docker-compose.yaml)).

| Environment variable | Default | Description |
| :------------------- | :------ | :---------- |
| `DAMSELFLY_ROOT` | (set at runtime) | Root directory of CM-Damselfly |
| `DAMSELFLY_SELF_ENDPOINT` | `localhost:8088` | Endpoint to access the Swagger API dashboard from outside |
| `DAMSELFLY_API_ALLOW_ORIGINS` | `*` | Allowed CORS origins |
| `DAMSELFLY_API_AUTH_ENABLED` | `true` | Enable basic auth for all routes |
| `DAMSELFLY_API_USERNAME` / `DAMSELFLY_API_PASSWORD` | `default` / `default` | Basic auth credentials |
| `DAMSELFLY_LKVSTORE_PATH` | `./db/damselfly.db` | Path of the K/V DB file |
| `DAMSELFLY_LOGFILE_PATH` | `./log/damselfly.log` | Path of the log file |
| `DAMSELFLY_LOGLEVEL` | `debug` | Log level (trace, debug, info, warn, error, fatal, panic) |
| `DAMSELFLY_LOGWRITER` | `both` | Log writer (file, stdout, both) |
| `DAMSELFLY_NODE_ENV` | `development` | Execution environment (development, production) |
| `GOPROXY` | `https://proxy.golang.org` | Go module proxies used to download the tagged model definitions |

### Default REST API URL and DB/log file path
- Swagger API URL<BR>
  - http://localhost:8088/damselfly/api (username: default / password: default)
  - To see the request body schema of a specific model version, choose `imdl/{version}/doc.json` or `smdl/{version}/doc.json` in **Select a definition** at the top of Swagger UI.
  - The default API definition is also served as YAML at http://localhost:8088/damselfly/api/doc.yaml. cm-cicada reads it to build its task components, including the request and response schemas.

- Swagger web UI URL<BR>
  - https://cloud-barista.github.io/api/?url=https://raw.githubusercontent.com/cloud-barista/cm-damselfly/refs/heads/main/api/swagger.yaml

- Default DB file path (The created and updated user migration models are stored to K/V DB as a file in the following location.)
  - When running from source code : ./cm-damselfly/cmd/cm-damselfly/db/damselfly.db
  - When running with docker compose : ./cm-damselfly/container-volume/cb-damselfly-container/db/damselfly.db

- Default log file path
  - When running from source code : ./cm-damselfly/cmd/cm-damselfly/log/damselfly.log
  - When running with docker compose : ./cm-damselfly/container-volume/cb-damselfly-container/log/damselfly.log

### Versions of migration models applied to the released Damselfly
| **cm-damselfly version** | **OnpremInfraModel<BR>/CloudInfraModel** |**SoftwareModel** |**RDBMSModel<BR>/ObjectStorageModel** |
| :----: | :-----: |:-----: |:-----: |
| v0.2.0 | v0.0.3 | - | - |
| v0.2.1 | v0.0.3 | - | - |
| v0.2.2 | v0.0.3 | - | - |
| v0.3.0 | v0.0.3 | - | - |
| v0.3.1 | v0.0.10 | - | - |
| v0.3.2 | v0.0.10 | - | - |
| v0.3.3 | v0.0.11 | - | - |
| v0.3.4 | v0.0.12 | - | - |
| v0.3.5 | v0.0.13 | - | - |
| v0.3.6 | v0.0.14 | - | - |
| v0.4.0 | v0.0.14 | - | - |
| v0.4.1 | v0.0.15 | - | - |
| v0.5.0 | v0.0.21 | v0.0.21 | - |
| v0.5.1 | v0.1.6 | v0.1.0 | - |
| v0.5.2 | v0.1.9 | v0.1.1 | - |
| v0.5.3 | v0.1.10 | v0.1.1 | - |
| v0.6.0 | v0.1.10 | v0.1.1 | - |
| v0.6.1 | v0.1.11 | v0.1.1 | - |
| v0.6.2 | v0.1.12 | v0.1.3 | - |
| v0.6.3 | v0.1.15 | v0.1.3 | - |
| v0.6.4 | v0.1.18 | v0.1.4 | -|
| v0.6.5 | v0.1.20 | v0.1.4 | v0.1.20 |
| v0.6.6 | v0.1.21 | v0.1.4 | v0.1.21 |
| v0.6.7 | v0.1.22 | v0.1.4 | v0.1.22 |
| v0.6.8 | v0.1.22 | v0.1.4 | v0.1.22 |
| v0.6.9 | v0.1.22 | v0.1.4 | v0.1.22 |
| main : v0.7.0 | v0.1.22 | v0.1.4 | v0.1.22 |

**_NOTE :_** Since the model version management features (after v0.6.3), the versions above are the ones built into CM-Damselfly (used for the default Swagger API definition). Models of older tagged versions can also be created by specifying the model version, and tags newer than these versions are not supported (see [Model version management](#model-version-management)).

### CM-Damselfly REST API user guide
- Discussion link : [How to use and test CM-Damselfly APIs (with test examples)](https://github.com/cloud-barista/cm-damselfly/discussions/25)
