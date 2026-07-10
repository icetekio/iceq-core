package routingkey

import "fmt"

func GetEventRun(taskName string) string {
	return fmt.Sprintf(eventRunTemplate, taskName)
}

func GetEventStop(taskName string) string {
	return fmt.Sprintf(eventStopTemplate, taskName)
}

func GetEventStatus(taskName string, taskStatus string, uuid string) string {
	return fmt.Sprintf(eventStatusTemplate, taskName, taskStatus, uuid)
}

func GetEventDefinition(taskName string, method string) string {
	return fmt.Sprintf(eventDefinitionTemplate, taskName, method)
}
