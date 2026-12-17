package location

import "slices"

// WorkModel is how the work is done at one location of a posting.
type WorkModel string

const (
	WorkModelOffice WorkModel = "office"
	WorkModelHybrid WorkModel = "hybrid"
	// WorkModelRemote means all of the work can be done remotely.
	WorkModelRemote WorkModel = "remote"
	// WorkModelOfficeAccess is an office that staff may use, never required.
	WorkModelOfficeAccess WorkModel = "office_access"
)

func workModels() []WorkModel {
	return []WorkModel{WorkModelOffice, WorkModelHybrid, WorkModelRemote, WorkModelOfficeAccess}
}

func (m WorkModel) isSupported() bool {
	return slices.Contains(workModels(), m)
}
