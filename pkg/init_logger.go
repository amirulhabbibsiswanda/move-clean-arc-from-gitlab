package pkg

import (
	"library-api/interfaces"

	"go.uber.org/zap"
)

var Logger interfaces.LoggerInterface

type SugarredLoggerStruct struct {
	logger *zap.SugaredLogger
}

func InitZapLogger() error {
	// if Logger != nil {
	// 	return nil
	// }

	// // sugarredLogger := zap.S()
	// options := []zap.Option{}
	// plainLogger, errCreateLogger := zap.NewProduction(options...)
	// if errCreateLogger != nil {
	// 	return errCreateLogger
	// }
	// sugarredLogger := plainLogger.Sugar()

	// // sugarredLoggerWithOption := sugarredLogger.WithOptions([]zap.Option{}...)
	// SetLogger(&SugarredLoggerStruct{logger: sugarredLogger})
	// return nil
	if Logger != nil {
		return nil
	}

	config := zap.NewProductionConfig()
	config.InitialFields = map[string]any{
		"service_name": "backend",
	}

	l, err := config.Build()
	if err != nil {
		return err
	}
	sl := l.Sugar()

	SetLogger(&SugarredLoggerStruct{logger: sl})
	return nil
}
func SetLogger(logger interfaces.LoggerInterface) {
	Logger = logger
}

func (sl *SugarredLoggerStruct) Debugf(template string, args ...any) {
	sl.logger.Debugf(template, args...)
}

func (sl *SugarredLoggerStruct) Debugw(msg string, keysAndValues ...any) {
	sl.logger.Debugw(msg, keysAndValues...)
}

func (l *SugarredLoggerStruct) Infof(template string, args ...any) {
	l.logger.Infof(template, args...)
}

func (l *SugarredLoggerStruct) Infow(msg string, keysAndValues ...any) {
	l.logger.Infow(msg, keysAndValues...)
}

func (l *SugarredLoggerStruct) Warnf(template string, args ...any) {
	l.logger.Warnf(template, args...)
}

func (l *SugarredLoggerStruct) Warnw(msg string, keysAndValues ...any) {
	l.logger.Warnw(msg, keysAndValues...)
}

func (l *SugarredLoggerStruct) Errorf(template string, args ...any) {
	l.logger.Errorf(template, args...)
}

func (l *SugarredLoggerStruct) Errorw(msg string, keysAndValues ...any) {
	l.logger.Errorw(msg, keysAndValues...)
}

func (l *SugarredLoggerStruct) Sync() error {
	return l.logger.Sync()
}
