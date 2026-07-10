package routingkey

const (
	Prefix                  = "iceq.task.v1."
	eventRunTemplate        = "iceq.task.v1.%s.run"
	eventStopTemplate       = "iceq.task.v1.%s.stop"
	eventStatusTemplate     = "iceq.task.v1.%s.status.%s.%s"
	eventDefinitionTemplate = "iceq.task.v1.%s.definition.%s"
)

type Index int

const (
	//Common Part for all kinds of messages
	IndexProduct        Index = 0
	IndexWorkload       Index = 1
	IndexVersion        Index = 2
	IndexTaskName       Index = 3
	IndexStateOperation Index = 4

	// Used in task updates
	IndexDefinitionOperations Index = 5

	// Used in status update messages
	IndexStatus          = 5
	IndexStatusTaskRunID = 6
)

type TaskIdentifierIndex int

const (
	TaskIdentifierIndexNamespace TaskIdentifierIndex = 0
	TaskIdentifierIndexName      TaskIdentifierIndex = 1
)
