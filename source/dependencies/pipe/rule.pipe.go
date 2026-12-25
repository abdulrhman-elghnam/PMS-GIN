package pipe

import (
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

type Text string

func (t *Text) UnmarshalText(typed []byte) error {
	*t = Text(strings.TrimSpace(string(typed)))
	return nil
}

func init() {
	rules := binding.Validator.Engine().(*validator.Validate)

	rules.RegisterTagNameFunc(func(field reflect.StructField) string {
		tag, sent := field.Tag.Lookup("json")
		if !sent {
			tag = field.Tag.Get("form")
		}
		name, _, _ := strings.Cut(tag, ",")
		return name
	})

	_ = rules.RegisterValidation("slug", matches(`^[a-z0-9]+(-[a-z0-9]+)*$`))
	_ = rules.RegisterValidation("projectkey", matches(`^[A-Z][A-Z0-9]{1,9}$`))

	_ = rules.RegisterValidation("date", func(field validator.FieldLevel) bool { return IsDate(field.Field().String()) })

	_ = rules.RegisterValidation("maxbytes", func(field validator.FieldLevel) bool {
		limit, err := strconv.Atoi(field.Param())
		return err == nil && len(field.Field().String()) <= limit
	})
}

func IsDate(text string) bool {
	day, err := time.Parse(time.DateOnly, text)
	return err == nil && day.Year() > 0
}

func matches(pattern string) validator.Func {
	compiled := regexp.MustCompile(pattern)
	return func(field validator.FieldLevel) bool { return compiled.MatchString(field.Field().String()) }
}
