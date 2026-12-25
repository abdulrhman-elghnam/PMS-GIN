package language

import (
	"github.com/gin-gonic/gin"
	"golang.org/x/text/language"
)

type Language int

const (
	English Language = iota
	Arabic
)

var supported = language.NewMatcher([]language.Tag{
	English: language.English,
	Arabic:  language.Arabic,
})

func Preferred(c *gin.Context) Language {
	_, index := language.MatchStrings(supported, c.GetHeader("Accept-Language"))
	return Language(index)
}
