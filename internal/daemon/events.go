package daemon

// EventType represents the type of daemon event
type EventType string

const (
	EventFileChanged  EventType = "fileChanged"
	EventIndexUpdated EventType = "indexUpdated"
	EventShutdown     EventType = "shutdown"
)

// Event represents an internal daemon event
type Event struct {
	Type EventType
	Data interface{}
}

// FileChangedEventData contains data for file change events
type FileChangedEventData struct {
	Path string
}

// IndexUpdatedEventData contains data for index update events
type IndexUpdatedEventData struct {
	FilesChanged int
}
