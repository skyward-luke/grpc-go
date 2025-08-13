package main

import (
	"reflect"
	"weather/nws"

	pb "weather/forecast"
)

func getForecastPeriods(forecast *nws.Forecast) ([]*pb.ForecastPeriod, error) {
	var pbFcPeriods []*pb.ForecastPeriod
	for _, fp := range forecast.Properties.Periods {
		pbF := &pb.ForecastPeriod{}
		err := copyFields(fp, pbF)
		if err != nil {
			return nil, err
		}
		pbF.ProbabilityOfPrecipitation = &pb.Measurement{
			UnitCode: &fp.ProbabilityOfPrecipitation.UnitCode,
			Value: &pb.Measurement_IntValue{
				IntValue: fp.ProbabilityOfPrecipitation.Value,
			},
		}
		pbFcPeriods = append(pbFcPeriods, pbF)
	}
	return pbFcPeriods, nil
}

// Copy field values between objects with mostly same field names & types
func copyFields(src, dst interface{}) error {
	srcVal := reflect.ValueOf(src)
	dstVal := reflect.ValueOf(dst)

	// Handle pointers
	if srcVal.Kind() == reflect.Ptr {
		srcVal = srcVal.Elem()
	}
	if dstVal.Kind() == reflect.Ptr {
		dstVal = dstVal.Elem()
	}

	srcType := srcVal.Type()

	// Iterate through source fields
	for i := 0; i < srcVal.NumField(); i++ {
		srcField := srcVal.Field(i)
		srcFieldName := srcType.Field(i).Name

		// Find matching field in destination
		dstField := dstVal.FieldByName(srcFieldName)
		if !dstField.IsValid() || !dstField.CanSet() {
			continue // Skip if field doesn't exist or can't be set
		}

		// Check if types are compatible
		if srcField.Type() == dstField.Type() {
			dstField.Set(srcField)
		} else if dstField.Kind() == reflect.Ptr && srcField.Type() == dstField.Type().Elem() {
			// Handle pointer fields - create new pointer and set value
			newPtr := reflect.New(srcField.Type())
			newPtr.Elem().Set(srcField)
			dstField.Set(newPtr)
		}
	}

	return nil
}
