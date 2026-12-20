package provider

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

type cronFieldValidator struct {
	name       string
	minimum    int
	maximum    int
	allowList  bool
	allowRange bool
	allowStep  bool
}

func (v cronFieldValidator) Description(_ context.Context) string {
	return v.acceptedValuesDescription()
}

func (v cronFieldValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v cronFieldValidator) ValidateString(
	_ context.Context,
	request validator.StringRequest,
	response *validator.StringResponse,
) {
	if request.ConfigValue.IsNull() || request.ConfigValue.IsUnknown() {
		return
	}

	if err := validateCronField(request.ConfigValue.ValueString(), v); err != nil {
		response.Diagnostics.AddAttributeError(
			request.Path,
			"Invalid cron "+v.name,
			err.Error(),
		)
	}
}

func validateCronField(value string, field cronFieldValidator) error {
	if value == "*" {
		return nil
	}

	if rawStep, ok := strings.CutPrefix(value, "*/"); ok {
		_, err := field.parseStep(rawStep)
		return err
	}

	if !field.allowList && strings.Contains(value, ",") {
		return fmt.Errorf("%s; lists are not supported", field.acceptedValuesDescription())
	}

	seen := make(map[int]struct{})
	for part := range strings.SplitSeq(value, ",") {
		start, end, step, err := field.parseItem(part)
		if err != nil {
			return err
		}
		for number := start; number <= end; number += step {
			if _, exists := seen[number]; exists {
				return fmt.Errorf("%s; list values must be unique", field.acceptedValuesDescription())
			}
			seen[number] = struct{}{}
		}
	}

	return nil
}

func (v cronFieldValidator) parseItem(item string) (start, end, step int, err error) {
	first, rest, isRange := strings.Cut(item, "-")
	start, err = parseCronNumber(first)
	if err != nil || start < v.minimum || start > v.maximum {
		return 0, 0, 0, errors.New(v.acceptedValuesDescription())
	}
	if !isRange {
		return start, start, 1, nil
	}
	if !v.allowRange {
		return 0, 0, 0, errors.New(v.acceptedValuesDescription())
	}

	last, rawStep, hasStep := strings.Cut(rest, "/")
	end, err = parseCronNumber(last)
	if err != nil || end < start || end > v.maximum {
		return 0, 0, 0, errors.New(v.acceptedValuesDescription())
	}
	step = 1
	if hasStep {
		step, err = v.parseStep(rawStep)
	}

	return start, end, step, err
}

func (v cronFieldValidator) parseStep(value string) (int, error) {
	if !v.allowStep {
		return 0, fmt.Errorf("%s; step expressions are not supported", v.acceptedValuesDescription())
	}

	step, err := parseCronNumber(value)
	if err != nil || step < 1 || step > v.maximum {
		return 0, fmt.Errorf("%s; step must be between 1 and %d", v.acceptedValuesDescription(), v.maximum)
	}

	return step, nil
}

func parseCronNumber(value string) (int, error) {
	if value == "" {
		return 0, strconv.ErrSyntax
	}
	for _, character := range value {
		if character < '0' || character > '9' {
			return 0, strconv.ErrSyntax
		}
	}

	return strconv.Atoi(value)
}

func (v cronFieldValidator) acceptedValuesDescription() string {
	forms := []string{
		`"*"`,
		fmt.Sprintf("an integer between %d and %d", v.minimum, v.maximum),
	}
	if v.allowStep {
		forms = append(forms, `"*/N"`)
	}
	if v.allowRange {
		forms = append(forms, `a range "A-B" or "A-B/N" with A <= B`)
	}
	if v.allowList {
		forms = append(forms, "a comma-separated list of integers or ranges")
	}

	return fmt.Sprintf(
		"The cron %s must be %s.",
		v.name,
		strings.Join(forms, ", "),
	)
}

func cronMinuteValidators() []validator.String {
	return []validator.String{cronFieldValidator{
		name:       "minute",
		minimum:    0,
		maximum:    59,
		allowList:  true,
		allowRange: true,
		allowStep:  true,
	}}
}

func cronHourValidators() []validator.String {
	return []validator.String{cronFieldValidator{
		name:       "hour",
		minimum:    0,
		maximum:    23,
		allowList:  true,
		allowRange: true,
		allowStep:  true,
	}}
}

func cronDayValidators() []validator.String {
	return []validator.String{cronFieldValidator{
		name:      "day",
		minimum:   1,
		maximum:   31,
		allowStep: true,
	}}
}

func cronWeekdayValidators() []validator.String {
	return []validator.String{cronFieldValidator{
		name:    "weekday",
		minimum: 0,
		maximum: 7,
	}}
}

func cronMonthValidators() []validator.String {
	return []validator.String{cronFieldValidator{
		name:      "month",
		minimum:   1,
		maximum:   12,
		allowStep: true,
	}}
}
