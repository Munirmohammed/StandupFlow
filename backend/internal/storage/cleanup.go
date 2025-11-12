package storage

import (
    "time"
    "standupflow/internal/models"
)

func PruneOldDrafts(days int) {
    cutoff := time.Now().Add(-time.Duration(days) * 24 * time.Hour)
    _ = DB().Where("created_at < ?", cutoff).Delete(&models.Draft{})
}