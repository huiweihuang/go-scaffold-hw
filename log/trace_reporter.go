package log

import (
	"github.com/sirupsen/logrus"
	"os"
)

type EETraceReporter struct {
	Logger   *logrus.Logger
	hostName string
}

func (r *EETraceReporter) getHostName() string {
	if r.hostName == "" {
		r.hostName, _ = os.Hostname()
	}
	return r.hostName
}

func (r *EETraceReporter) Close() {
	if r.Logger != nil {
		r.Logger.Writer().Close()
	}
}
