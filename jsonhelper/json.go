package jsonhelper

import (
	"bytes"
	j "encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// WriteToJSONFile writes the specified object as a JSON file to the specified path
func WriteToJSONFile(path string, object interface{}, isOverwrite bool) error {
	if path == "" {
		return fmt.Errorf("path is not specified")
	}
	path = filepath.Clean(path)
	if object == nil {
		return fmt.Errorf("object cannot be empty")
	}

	if _, err := os.Stat(path); err == nil {
		if !isOverwrite {
			return fmt.Errorf("file [%s] is already exist", path)
		}
		errRemove := os.Remove(path)
		if errRemove != nil {
			return errRemove
		}
	}

	file, errOpen := os.OpenFile(path, os.O_CREATE|os.O_WRONLY, 0600)
	if errOpen != nil {
		return errOpen
	}
	defer func() { _ = file.Close() }()

	if err := j.NewEncoder(file).Encode(object); err != nil {
		return err
	}
	// A failed close can mean that the file was not written in full.
	return file.Close()
}

// GetJSONString returns a JSON string of the specified object
func GetJSONString(object interface{}) (string, error) {
	buf, err := GetJSONStringBuffer(object)
	return buf.String(), err
}

// GetJSONStringBuffer returns a buffer of JSON string of the specified object
func GetJSONStringBuffer(object interface{}) (*bytes.Buffer, error) {
	buf := bytes.NewBufferString("")
	encoder := j.NewEncoder(buf)
	err := encoder.Encode(object)
	if err != nil {
		return nil, err
	}
	return buf, nil
}

// ParseJSONReader parses JSON string from the specified reader and fill the content
// into the output object
func ParseJSONReader(json io.Reader, output interface{}) error {
	err := j.NewDecoder(json).Decode(&output)
	if err != nil {
		return err
	}
	return nil
}

// ParseJSONString parses JSON string from the specified reader and fill the content
// into the output object
func ParseJSONString(jsonString string, output interface{}) error {
	buf := bytes.NewBufferString(jsonString)
	return ParseJSONReader(buf, output)
}

func ParseJSONFromBytes(v interface{}, b []byte) (err error) {
	if err = j.Unmarshal(b, v); err != nil {
		return err
	}
	return nil
}
