package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"reflect"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"

	"pos-api/internal/response"
)

func init() {
	engine, ok := binding.Validator.Engine().(*validator.Validate)
	if !ok {
		return
	}
	engine.RegisterTagNameFunc(func(field reflect.StructField) string {
		if name := strings.SplitN(field.Tag.Get("json"), ",", 2)[0]; name != "" && name != "-" {
			return name
		}
		if name := strings.SplitN(field.Tag.Get("form"), ",", 2)[0]; name != "" && name != "-" {
			return name
		}
		return field.Name
	})
}

func bindJSON(c *gin.Context, dst any) bool {
	if err := c.ShouldBindJSON(dst); err != nil {
		if errors.Is(err, io.EOF) {
			response.Fail(c, http.StatusBadRequest, "payload tidak valid", response.FieldError{
				Field:   "body",
				Message: "body wajib diisi",
			})
			return false
		}
		response.Fail(c, http.StatusBadRequest, "payload tidak valid", translateBindingError(err)...)
		return false
	}
	return true
}

func bindQuery(c *gin.Context, dst any) bool {
	if err := c.ShouldBindQuery(dst); err != nil {
		response.Fail(c, http.StatusBadRequest, "parameter tidak valid", translateBindingError(err)...)
		return false
	}
	return true
}

func translateBindingError(err error) []response.FieldError {
	var validationErrs validator.ValidationErrors
	if errors.As(err, &validationErrs) {
		fields := make([]response.FieldError, 0, len(validationErrs))
		for _, fieldErr := range validationErrs {
			fields = append(fields, response.FieldError{
				Field:   fieldErr.Field(),
				Message: validationMessage(fieldErr),
			})
		}
		return fields
	}

	var typeErr *json.UnmarshalTypeError
	if errors.As(err, &typeErr) {
		return []response.FieldError{{
			Field:   typeErr.Field,
			Message: "tipe data tidak sesuai",
		}}
	}

	var syntaxErr *json.SyntaxError
	if errors.As(err, &syntaxErr) {
		return []response.FieldError{{
			Field:   "body",
			Message: "body harus berupa JSON yang valid",
		}}
	}

	return []response.FieldError{{
		Field:   "body",
		Message: "payload tidak dapat dibaca",
	}}
}

func validationMessage(fieldErr validator.FieldError) string {
	switch fieldErr.Tag() {
	case "required":
		return "wajib diisi"
	case "min":
		if fieldErr.Kind() == reflect.String {
			return "minimal " + fieldErr.Param() + " karakter"
		}
		return "minimal " + fieldErr.Param()
	case "max":
		if fieldErr.Kind() == reflect.String {
			return "maksimal " + fieldErr.Param() + " karakter"
		}
		return "maksimal " + fieldErr.Param()
	case "gte":
		return "tidak boleh kurang dari " + fieldErr.Param()
	case "lte":
		return "tidak boleh lebih dari " + fieldErr.Param()
	case "oneof":
		return "harus salah satu dari: " + fieldErr.Param()
	case "email":
		return "format email tidak valid"
	default:
		return "nilai tidak valid"
	}
}

func parseID(c *gin.Context) (uint64, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		response.Fail(c, http.StatusBadRequest, "id tidak valid", response.FieldError{
			Field:   "id",
			Message: "id harus bilangan bulat positif",
		})
		return 0, false
	}
	return id, true
}
