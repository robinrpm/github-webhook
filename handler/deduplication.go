
package handler

import "sync"

var (
    processedEvents = make(map[string]bool)
    eventMutex      sync.Mutex
)

func IsDuplicateEvent(deliveryID string) bool {
    eventMutex.Lock()
    defer eventMutex.Unlock()

    if processedEvents[deliveryID] {
        return true
    }

    processedEvents[deliveryID] = true
    return false
}
