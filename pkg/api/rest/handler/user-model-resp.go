package handler

import (
	cloudmodel "github.com/cloud-barista/cm-beetle/imdl/cloud-model"
	"github.com/cloud-barista/cm-beetle/imdl/lineage"
	onpremisemodel "github.com/cloud-barista/cm-beetle/imdl/on-premise-model"
	rdbmsmodel "github.com/cloud-barista/cm-beetle/imdl/rdbms-model"
	storagemodel "github.com/cloud-barista/cm-beetle/imdl/storage-model"
	softwaremodel "github.com/cloud-barista/cm-grasshopper/smdl"
)

// [Note]
// The structs in this file are used only for the Swagger API documentation (the response schemas).
// The handlers respond with the stored models as they are (map[string]interface{}), so these structs must
// list the same JSON fields as the stored records plus the fields added by decorateModel() (see user-model-resp_test.go).
// The response schemas are also read by cm-cicada to build the 'response_schema' of its task components, with which
// the workflow editor of cm-butterfly lets a user pass a part of a task result to the next task.
// Do not add doc comments to the fields whose type is a struct (e.g. CloudInfraModel): swag wraps a commented
// $ref field in 'allOf', which cm-cicada cannot resolve into the task component 'response_schema'.

// InfraModelResp is the response of GET / PUT /infra-model/{id}, POST /infra-model and (an item of) GET /infra-model.
// Only one of OnpremInfraModel / CloudInfraModel is included according to 'modelType' of the model.
type InfraModelResp struct {
	Id               string                       `json:"id"`
	UserId           string                       `json:"userId"`
	IsInitUserModel  bool                         `json:"isInitUserModel"`
	UserModelName    string                       `json:"userModelName"`
	UserModelVer     string                       `json:"userModelVersion"`
	Description      string                       `json:"description"`
	CreateTime       string                       `json:"createTime"`
	UpdateTime       string                       `json:"updateTime"`
	IsCloudModel     bool                         `json:"isCloudModel"`
	ModelType        string                       `json:"modelType"`
	Category         string                       `json:"category" enums:"infra"`
	ModelStage       string                       `json:"modelStage" enums:"source,planning,target"`
	OnPremModelVer   string                       `json:"onpremModelVersion,omitempty"`
	CloudModelVer    string                       `json:"cloudModelVersion,omitempty"`
	CSP              string                       `json:"csp,omitempty"`
	Region           string                       `json:"region,omitempty"`
	Zone             string                       `json:"zone,omitempty"`
	Lineage          lineage.MigrationLineage     `json:"lineage"`
	OnpremInfraModel *onpremisemodel.OnpremInfra  `json:"onpremiseInfraModel,omitempty"`
	CloudInfraModel  *cloudmodel.RecommendedInfra `json:"cloudInfraModel,omitempty"`
}

// InfraModelConvertResp is the response of GET /infra-model/{id}/convert.
type InfraModelConvertResp struct {
	InfraModelResp
	Conversion InfraModelConversion `json:"conversion"`
}

// SoftwareModelResp is the response of GET / PUT /software-model/{id}, POST /software-model and (an item of) GET /software-model.
// A source or planning model has SourceSoftwareModel, and a target model has TargetSoftwareModel.
type SoftwareModelResp struct {
	Id                  string                                     `json:"id"`
	UserId              string                                     `json:"userId"`
	NodeId              string                                     `json:"nodeId,omitempty"`
	IsInitUserModel     bool                                       `json:"isInitUserModel"`
	UserModelName       string                                     `json:"userModelName"`
	UserModelVer        string                                     `json:"userModelVersion"`
	Description         string                                     `json:"description"`
	SoftwareModelVer    string                                     `json:"softwareModelVersion"`
	CreateTime          string                                     `json:"createTime"`
	UpdateTime          string                                     `json:"updateTime"`
	IsSoftwareModel     bool                                       `json:"isSoftwareModel"`
	ModelType           string                                     `json:"modelType"`
	Category            string                                     `json:"category" enums:"software"`
	ModelStage          string                                     `json:"modelStage" enums:"source,planning,target"`
	Lineage             lineage.MigrationLineage                   `json:"lineage"`
	SourceSoftwareModel *softwaremodel.SourceGroupSoftwareProperty `json:"sourceSoftwareModel,omitempty"`
	TargetSoftwareModel *softwaremodel.TargetGroupSoftwareProperty `json:"targetSoftwareModel,omitempty"`
}

// SoftwareModelConvertResp is the response of GET /software-model/{id}/convert.
type SoftwareModelConvertResp struct {
	SoftwareModelResp
	Conversion SoftwareModelConversion `json:"conversion"`
}

// RDBMSModelResp is the response of GET / PUT /rdbms-model/{id}, POST /rdbms-model and (an item of) GET /rdbms-model.
// A source or planning model has SourceRDBMSModel, and a target model has TargetRDBMSModel.
type RDBMSModelResp struct {
	Id               string                       `json:"id"`
	UserId           string                       `json:"userId"`
	NodeId           string                       `json:"nodeId,omitempty"`
	IsInitUserModel  bool                         `json:"isInitUserModel"`
	UserModelName    string                       `json:"userModelName"`
	UserModelVer     string                       `json:"userModelVersion"`
	Description      string                       `json:"description"`
	RDBMSModelVer    string                       `json:"rdbmsModelVersion"`
	CreateTime       string                       `json:"createTime"`
	UpdateTime       string                       `json:"updateTime"`
	IsRDBMSModel     bool                         `json:"isRDBMSModel"`
	ModelType        string                       `json:"modelType"`
	Category         string                       `json:"category" enums:"rdbms"`
	ModelStage       string                       `json:"modelStage" enums:"source,planning,target"`
	Lineage          lineage.MigrationLineage     `json:"lineage"`
	SourceRDBMSModel *rdbmsmodel.SourceRDBMS      `json:"sourceRDBMSModel,omitempty"`
	TargetRDBMSModel *rdbmsmodel.RecommendedRDBMS `json:"targetRDBMSModel,omitempty"`
}

// RDBMSModelConvertResp is the response of GET /rdbms-model/{id}/convert.
type RDBMSModelConvertResp struct {
	RDBMSModelResp
	Conversion RDBMSModelConversion `json:"conversion"`
}

// ObjectStorageModelResp is the response of GET / PUT /object-storage-model/{id}, POST /object-storage-model and
// (an item of) GET /object-storage-model.
// A source or planning model has SourceObjectStorageModel, and a target model has TargetObjectStorageModel.
type ObjectStorageModelResp struct {
	Id                       string                                 `json:"id"`
	UserId                   string                                 `json:"userId"`
	NodeId                   string                                 `json:"nodeId,omitempty"`
	IsInitUserModel          bool                                   `json:"isInitUserModel"`
	UserModelName            string                                 `json:"userModelName"`
	UserModelVer             string                                 `json:"userModelVersion"`
	Description              string                                 `json:"description"`
	ObjectStorageModelVer    string                                 `json:"objectStorageModelVersion"`
	CreateTime               string                                 `json:"createTime"`
	UpdateTime               string                                 `json:"updateTime"`
	IsObjectStorageModel     bool                                   `json:"isObjectStorageModel"`
	ModelType                string                                 `json:"modelType"`
	Category                 string                                 `json:"category" enums:"objectStorage"`
	ModelStage               string                                 `json:"modelStage" enums:"source,planning,target"`
	Lineage                  lineage.MigrationLineage               `json:"lineage"`
	SourceObjectStorageModel *storagemodel.SourceObjectStorage      `json:"sourceObjectStorageModel,omitempty"`
	TargetObjectStorageModel *storagemodel.RecommendedObjectStorage `json:"targetObjectStorageModel,omitempty"`
}

// ObjectStorageModelConvertResp is the response of GET /object-storage-model/{id}/convert.
type ObjectStorageModelConvertResp struct {
	ObjectStorageModelResp
	Conversion ObjectStorageModelConversion `json:"conversion"`
}
