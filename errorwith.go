package log

// ErrorWith logs an error and returns it for one-liner error handling.
func ErrorWith(l *Logger, err error, msg string, keyvals ...any) error {
	if err == nil {
		return nil
	}
	kv := append([]any{"error", err}, keyvals...)
	l.Error(msg, kv...)
	return err
}
