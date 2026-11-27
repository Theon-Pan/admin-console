package locale // import "admin-console/internal/locale"
import "errors"

type LocalizedMessage struct {
	translationKey  string
	translationArgs []any
}

func NewLocalizedMessage(translationKey string, translationArgs ...any) *LocalizedMessage {
	return &LocalizedMessage{translationKey: translationKey, translationArgs: translationArgs}
}

func (v *LocalizedMessage) String() string {
	return NewPrinter("zh_CN").Printf(v.translationKey, v.translationArgs...)
}

func (v *LocalizedMessage) Error() error {
	return errors.New(v.String())
}

func (v *LocalizedMessage) Translate(language string) string {
	return NewPrinter(language).Printf(v.translationKey, v.translationArgs...)
}
