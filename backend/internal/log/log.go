package log

import (
    "github.com/rs/zerolog"
    "github.com/rs/zerolog/log"
    "os"
)

func Init() zerolog.Logger {
    zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
    logger := log.Output(zerolog.ConsoleWriter{Out: os.Stdout})
    return logger
}