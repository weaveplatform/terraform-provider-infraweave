package constants

// Terraform operations determine retry and missing-resource handling.
const (
	// A missing object during the first read can indicate propagation delay.
	TfOperationCreate = "Create"
	// Only an ordinary refresh may remove a confirmed missing object.
	TfOperationRead = "Read"
	// Retain the existing identity while the updated object propagates.
	TfOperationUpdate = "Update"
	// A confirmed missing object satisfies the deletion request.
	TfOperationDelete         = "Delete"
	TfOperationImportState    = "ImportState"
	TfOperationList           = "List"
	TfOperationModifyPlan     = "ModifyPlan"
	TfOperationValidateConfig = "ValidateConfig"
	TfOperationConfigure      = "Configure"
)
