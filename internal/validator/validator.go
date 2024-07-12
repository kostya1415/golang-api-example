package validator

import (
	"coupons/coupons/errs"
	"errors"
	"github.com/go-playground/locales/en"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	enTranslations "github.com/go-playground/validator/v10/translations/en"
	"strings"
)

type Validator struct {
	validate *validator.Validate
}

func NewValidator(validate *validator.Validate) (*Validator, error) {
	v := Validator{validate: validate}
	if err := v.registerTranslation(); err != nil {
		return nil, err
	}

	return &v, nil
}

func (v *Validator) ValidateStruct(s interface{}) error {
	err := v.validate.Struct(s)

	if err == nil {
		return nil
	}

	var valErrs validator.ValidationErrors
	var errMessages []string

	if errors.As(err, &valErrs) {
		for _, e := range valErrs {
			errMessages = append(errMessages, e.Error())
		}
	}

	return errs.NewErrorInvalidData(strings.Join(errMessages, ", "))
}

func (v *Validator) registerTranslation() error {
	translator := en.New()
	uni := ut.New(translator, translator)

	transEN, found := uni.GetTranslator(translator.Locale())
	if !found {
		return errors.New("translator not found")
	}

	if err := enTranslations.RegisterDefaultTranslations(v.validate, transEN); err != nil {
		return err
	}

	if err := v.validate.RegisterTranslation("required", transEN, func(ut ut.Translator) error {
		return ut.Add("required", "{0} is a required field", true)
	}, func(ut ut.Translator, fe validator.FieldError) string {
		t, _ := ut.T("required", fe.Field())
		return t
	}); err != nil {
		return err
	}

	if err := v.validate.RegisterTranslation("max", transEN, func(ut ut.Translator) error {
		return ut.Add("max", "{0} is too long", true)
	}, func(ut ut.Translator, fe validator.FieldError) string {
		t, _ := ut.T("max", fe.Field())
		return t
	}); err != nil {
		return err
	}

	return nil
}
