package logger

import (
	"context"
	"os"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// ANSI Color codes
const (
	ColorReset  = "\033[0m"
	ColorRed    = "\033[31m"
	ColorGreen  = "\033[32m"
	ColorYellow = "\033[33m"
	ColorBlue   = "\033[34m"
	ColorPurple = "\033[35m"
	ColorCyan   = "\033[36m"
	ColorWhite  = "\033[37m"
	ColorGray   = "\033[90m"
	ColorBold   = "\033[1m"
)

func getLevelColor(level zapcore.Level) string {
	switch level {
	case zapcore.DebugLevel:
		return ColorGray
	case zapcore.InfoLevel:
		return ColorGreen
	case zapcore.WarnLevel:
		return ColorYellow
	case zapcore.ErrorLevel:
		return ColorRed
	case zapcore.FatalLevel, zapcore.PanicLevel:
		return ColorRed + ColorBold
	default:
		return ColorWhite
	}
}

type Logger interface {
	GetZapLogger() *zap.Logger
	Named(name string) *logger
	With(fields ...zap.Field) *logger
	Info(ctx context.Context, msg string, fields ...zap.Field)
	Warn(ctx context.Context, msg string, fields ...zap.Field)
	Error(ctx context.Context, msg string, fields ...zap.Field)
	Debug(ctx context.Context, msg string, fields ...zap.Field)
	Fatal(ctx context.Context, msg string, fields ...zap.Field)
	Panic(ctx context.Context, msg string, fields ...zap.Field)
	extract(ctx context.Context) []zap.Field
}

type Options struct {
	ExtractFieldS       []ExtractField
	IgnoreDefaultFields bool
}

type ExtractField struct {
	KeyInContext string
	Func         func(any) zap.Field
}

type logger struct {
	logger  *zap.Logger
	options Options
}

func (l *logger) GetZapLogger() *zap.Logger {
	return l.logger
}

func (l *logger) Named(name string) *logger {
	return &logger{logger: l.logger.Named(name), options: l.options}
}

func (l *logger) With(fields ...zap.Field) *logger {
	return &logger{logger: l.logger.With(fields...), options: l.options}
}

func (l *logger) Info(ctx context.Context, msg string, fields ...zap.Field) {
	allFields := append(l.extract(ctx), fields...)
	l.logger.With(allFields...).Info(msg)
}

func (l *logger) Warn(ctx context.Context, msg string, fields ...zap.Field) {
	allFields := append(l.extract(ctx), fields...)
	l.logger.With(allFields...).Warn(msg)
}

func (l *logger) Error(ctx context.Context, msg string, fields ...zap.Field) {
	allFields := append(l.extract(ctx), fields...)
	l.logger.With(allFields...).Error(msg)
}

func (l *logger) Debug(ctx context.Context, msg string, fields ...zap.Field) {
	allFields := append(l.extract(ctx), fields...)
	l.logger.With(allFields...).Debug(msg)
}

func (l *logger) Fatal(ctx context.Context, msg string, fields ...zap.Field) {
	allFields := append(l.extract(ctx), fields...)
	l.logger.With(allFields...).Fatal(msg)
}

func (l *logger) Panic(ctx context.Context, msg string, fields ...zap.Field) {
	allFields := append(l.extract(ctx), fields...)
	l.logger.With(allFields...).Panic(msg)
}

func (l *logger) extract(ctx context.Context) []zap.Field {
	var fields []zap.Field
	fields = append(fields, zap.String("timestamp", time.Now().Format(time.RFC3339)))

	if ctx != nil {
		// Extract configured fields
		for _, field := range l.options.ExtractFieldS {
			if v := ctx.Value(field.KeyInContext); v != nil {
				fields = append(fields, field.Func(v))
			}
		}

		// Extract HTTP request information
		if method := ctx.Value("http_method"); method != nil {
			if methodStr, ok := method.(string); ok {
				fields = append(fields, zap.String("http_method", methodStr))
			}
		}

		if url := ctx.Value("http_url"); url != nil {
			if urlStr, ok := url.(string); ok {
				fields = append(fields, zap.String("http_url", urlStr))
			}
		}

		if userAgent := ctx.Value("http_user_agent"); userAgent != nil {
			if uaStr, ok := userAgent.(string); ok {
				fields = append(fields, zap.String("http_user_agent", uaStr))
			}
		}

		if remoteAddr := ctx.Value("http_remote_addr"); remoteAddr != nil {
			if addrStr, ok := remoteAddr.(string); ok {
				fields = append(fields, zap.String("http_remote_addr", addrStr))
			}
		}

		// Extract HTTP response information
		if statusCode := ctx.Value("http_status_code"); statusCode != nil {
			if status, ok := statusCode.(int); ok {
				fields = append(fields, zap.Int("http_status_code", status))
			}
		}

		if responseSize := ctx.Value("http_response_size"); responseSize != nil {
			if size, ok := responseSize.(int64); ok {
				fields = append(fields, zap.Int64("http_response_size", size))
			}
		}

		// Extract request body (if available and not too large)
		if requestBody := ctx.Value("http_request_body"); requestBody != nil {
			if bodyStr, ok := requestBody.(string); ok && len(bodyStr) <= 1000 {
				fields = append(fields, zap.String("http_request_body", bodyStr))
			}
		}

		// Extract response body (if available and not too large)
		if responseBody := ctx.Value("http_response_body"); responseBody != nil {
			if bodyStr, ok := responseBody.(string); ok && len(bodyStr) <= 1000 {
				fields = append(fields, zap.String("http_response_body", bodyStr))
			}
		}
	}
	return fields
}

func NewLogger(zapLogger *zap.Logger, options Options) Logger {
	if !options.IgnoreDefaultFields {
		options.ExtractFieldS = append(options.ExtractFieldS, ExtractField{
			KeyInContext: "request_id",
			Func: func(v any) zap.Field {
				if vString, ok := v.(string); ok {
					return zap.String("request_id", vString)
				}
				return zap.Skip()
			},
		})
		options.ExtractFieldS = append(options.ExtractFieldS, ExtractField{
			KeyInContext: "x-user-id",
			Func: func(v any) zap.Field {
				if vString, ok := v.(string); ok {
					return zap.String("x-user-id", vString)
				}
				return zap.Skip()
			},
		})
		options.ExtractFieldS = append(options.ExtractFieldS, ExtractField{
			KeyInContext: "request-start-time",
			Func: func(v any) zap.Field {
				if vTime, ok := v.(time.Time); ok {
					return zap.Float64("request_duration_ms", float64(time.Since(vTime).Milliseconds()))
				}
				return zap.Skip()
			},
		})
	}

	return &logger{logger: zapLogger, options: options}
}

// NewDefaultLogger creates a logger with default configuration
func NewDefaultLogger() Logger {
	zapLogger, _ := zap.NewProduction()
	return NewLogger(zapLogger, Options{})
}

// NewDevelopmentLogger creates a logger with development configuration
func NewDevelopmentLogger() Logger {
	zapLogger, _ := zap.NewDevelopment()
	return NewLogger(zapLogger, Options{})
}

// NewColoredLogger creates a logger with colored output for development
func NewColoredLogger() Logger {
	config := zap.NewDevelopmentConfig()
	config.EncoderConfig.TimeKey = "timestamp"
	config.EncoderConfig.EncodeTime = zapcore.TimeEncoderOfLayout("2006-01-02 15:04:05")
	config.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	config.EncoderConfig.EncodeCaller = zapcore.ShortCallerEncoder
	
	core := zapcore.NewCore(
		zapcore.NewConsoleEncoder(config.EncoderConfig),
		zapcore.AddSync(os.Stdout),
		zapcore.DebugLevel,
	)
	zapLogger := zap.New(core, zap.AddCaller(), zap.AddStacktrace(zapcore.ErrorLevel))
	
	return NewLogger(zapLogger, Options{})
}

// NewColoredProductionLogger creates a production logger with colored output
func NewColoredProductionLogger() Logger {
	config := zap.NewProductionConfig()
	config.EncoderConfig.TimeKey = "timestamp"
	config.EncoderConfig.EncodeTime = zapcore.TimeEncoderOfLayout("2006-01-02 15:04:05")
	config.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	config.EncoderConfig.EncodeCaller = zapcore.ShortCallerEncoder
	
	core := zapcore.NewCore(
		zapcore.NewJSONEncoder(config.EncoderConfig),
		zapcore.AddSync(os.Stdout),
		zapcore.InfoLevel,
	)
	zapLogger := zap.New(core, zap.AddCaller(), zap.AddStacktrace(zapcore.ErrorLevel))
	
	return NewLogger(zapLogger, Options{})
}

// NewSmartLogger creates a logger that automatically detects if colors are supported
func NewSmartLogger() Logger {
	// Check if we're in a terminal that supports colors
	if isColorTerminal() {
		return NewColoredLogger()
	}
	return NewDefaultLogger()
}

// isColorTerminal checks if the current terminal supports colors
func isColorTerminal() bool {
	// Check if we're in a TTY and if the TERM environment variable indicates color support
	term := os.Getenv("TERM")
	if term == "" {
		return false
	}

	// Check for common color-capable terminals
	colorTerms := []string{"xterm", "xterm-256color", "screen", "screen-256color", "tmux", "tmux-256color", "linux", "cygwin"}
	for _, colorTerm := range colorTerms {
		if term == colorTerm || len(term) >= len(colorTerm) && term[:len(colorTerm)] == colorTerm {
			return true
		}
	}

	// Check for COLORTERM environment variable
	if os.Getenv("COLORTERM") != "" {
		return true
	}

	return false
}

// NewCustomColoredLogger creates a logger with custom color configuration
func NewCustomColoredLogger(enableColors bool, logLevel string) Logger {
	if !enableColors {
		return NewDefaultLogger()
	}
	
	config := zap.NewDevelopmentConfig()
	config.EncoderConfig.TimeKey = "timestamp"
	config.EncoderConfig.EncodeTime = zapcore.TimeEncoderOfLayout("2006-01-02 15:04:05")
	config.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	config.EncoderConfig.EncodeCaller = zapcore.ShortCallerEncoder
	
	// Set log level
	var level zapcore.Level
	switch logLevel {
	case "debug":
		level = zapcore.DebugLevel
	case "info":
		level = zapcore.InfoLevel
	case "warn":
		level = zapcore.WarnLevel
	case "error":
		level = zapcore.ErrorLevel
	default:
		level = zapcore.InfoLevel
	}
	
	core := zapcore.NewCore(
		zapcore.NewConsoleEncoder(config.EncoderConfig),
		zapcore.AddSync(os.Stdout),
		level,
	)
	zapLogger := zap.New(core, zap.AddCaller(), zap.AddStacktrace(zapcore.ErrorLevel))
	
	return NewLogger(zapLogger, Options{})
}

// HTTP context keys for easy access
const (
	HTTPMethodKey       = "http_method"
	HTTPURLKey          = "http_url"
	HTTPUserAgentKey    = "http_user_agent"
	HTTPRemoteAddrKey   = "http_remote_addr"
	HTTPStatusCodeKey   = "http_status_code"
	HTTPResponseSizeKey = "http_response_size"
	HTTPRequestBodyKey  = "http_request_body"
	HTTPResponseBodyKey = "http_response_body"
)

// WithHTTPRequest adds HTTP request information to the context
func WithHTTPRequest(ctx context.Context, method, url, userAgent, remoteAddr string) context.Context {
	ctx = context.WithValue(ctx, HTTPMethodKey, method)
	ctx = context.WithValue(ctx, HTTPURLKey, url)
	ctx = context.WithValue(ctx, HTTPUserAgentKey, userAgent)
	ctx = context.WithValue(ctx, HTTPRemoteAddrKey, remoteAddr)
	return ctx
}

// WithHTTPResponse adds HTTP response information to the context
func WithHTTPResponse(ctx context.Context, statusCode int, responseSize int64) context.Context {
	ctx = context.WithValue(ctx, HTTPStatusCodeKey, statusCode)
	ctx = context.WithValue(ctx, HTTPResponseSizeKey, responseSize)
	return ctx
}

// WithHTTPBody adds HTTP request/response body to the context
func WithHTTPBody(ctx context.Context, requestBody, responseBody string) context.Context {
	if requestBody != "" {
		ctx = context.WithValue(ctx, HTTPRequestBodyKey, requestBody)
	}
	if responseBody != "" {
		ctx = context.WithValue(ctx, HTTPResponseBodyKey, responseBody)
	}
	return ctx
}
