package helper

import "github.com/go-playground/validator/v10"

type ValidationErrorData struct {
	Key     string `json:"key"`
	Message string `json:"message"`
}

func ErrorValidationFormatter(errors validator.ValidationErrors) []ValidationErrorData {
	formattedErrors := make([]ValidationErrorData, len(errors))
	for i, err := range errors {
		errorKey := ValidationBuildErrorFormattedKey(err.StructNamespace())
		formattedErrors[i] = ValidationErrorData{
			Key:     errorKey,
			Message: ErrorFormatValidationMessageGenerator(errorKey, err.Tag(), err.Param()),
		}
	}
	return formattedErrors
}

func ErrorFormatValidationMessageGenerator(field, tag, param string) string {
	message := "Field validation for '" + field + "' failed on the '" + tag + "' tag"
	switch tag {
	case "required":
		message = field + " cannot be empty."
	case "oneof":
		message = "Invalid value of " + field + " one of " + param
	case "datetime":
		message = "Invalid date time format for " + field + "."
	case "required_if":
		message = field + " cannot be empty if " + param + "."
	case "min":
		message = field + " minimum value is " + param + "."
	case "max":
		message = field + " maximum value is " + param + "."
	case "len":
		message = field + " must be exactly " + param + " digits."
	case "uuid":
		message = "Invalid format of " + field + "."
	case "not_only_space":
		message = field + " value cannot be only 'space'."
	}

	return message
}
