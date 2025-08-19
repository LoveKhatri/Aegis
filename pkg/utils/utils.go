package utils

import (
	"github.com/LoveKhatri/aegis/pkg/logger"
	"go.uber.org/zap"
)

func HandleError(err error, message *string) {
	if err != nil {
		logger.Error(*message, zap.Error(err))
	}
}
