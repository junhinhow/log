package log

// Disable completely disables logging on this logger by setting
// the level to the maximum value and discarding output.
func (l *Logger) Disable() {
	l.SetLevel(Level(noLevel))
}

// Enable re-enables logging at the given level.
func (l *Logger) Enable(level Level) {
	l.SetLevel(level)
}
