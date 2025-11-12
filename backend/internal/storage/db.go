package storage

import (
    "path/filepath"
    "sync"

    "gorm.io/driver/sqlite"
    "gorm.io/gorm"
)

var once sync.Once
var db *gorm.DB

func Init(dataDir string) (*gorm.DB, error) {
    var err error
    once.Do(func() {
        p := filepath.Join(dataDir, "standupflow.db")
        db, err = gorm.Open(sqlite.Open(p), &gorm.Config{})
    })
    return db, err
}

func DB() *gorm.DB { return db }