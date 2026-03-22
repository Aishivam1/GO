package main

import (
	"fmt"
	"reflect"
)

// Recursive function to display values
func display(value interface{}, indent string) {

	v := reflect.ValueOf(value)

	switch v.Kind() {

	case reflect.Struct:
		fmt.Println(indent, "Struct:")
		for i := 0; i < v.NumField(); i++ {
			field := v.Type().Field(i)
			fmt.Println(indent, field.Name, ":")
			display(v.Field(i).Interface(), indent+"  ")
		}

	case reflect.Slice:
		fmt.Println(indent, "Slice:")
		for i := 0; i < v.Len(); i++ {
			display(v.Index(i).Interface(), indent+"  ")
		}

	case reflect.Map:
		fmt.Println(indent, "Map:")
		for _, key := range v.MapKeys() {
			fmt.Println(indent, "Key:", key)
			display(v.MapIndex(key).Interface(), indent+"  ")
		}

	default:
		fmt.Println(indent, v.Interface())
	}
}

// Sample struct
type Persondata struct {
	Name    string
	Age     int
	Hobbies []string
}

func main() {

	// Complex data
	data := map[string]interface{}{
		"user": Persondata{
			Name:    "Shivam",
			Age:     20,
			Hobbies: []string{"Reading", "Coding"},
		},
		"score": []int{90, 85, 88},
	}

	// Call recursive display
	display(data, "")
}
