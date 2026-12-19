package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/Pokkofonee/population-analyzer/analyzer"
)

const (
	schemaVersion = 2
	maxInputBytes = 1 << 20 // 1 MiB
)

type SavedDataset struct {
	SchemaVersion int    `json:"schemaVersion"`
	Variant       int    `json:"variant"`
	Subject       string `json:"subject"`
	Unit          string `json:"unit"`
	DisplayUnit   string `json:"displayUnit,omitempty"`
	Source        string `json:"source"`
	ObservedAt    string `json:"observedAt"`
	Seed          *int64 `json:"seed,omitempty"`
	Values        []int  `json:"values"`
}

func marshalDataset(data SavedDataset) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetIndent("", "  ")
	if err := enc.Encode(data); err != nil {
		return nil, fmt.Errorf("кодування JSON: %w", err)
	}
	return buf.Bytes(), nil
}

func loadDataset(r io.Reader) (SavedDataset, error) {
	var data SavedDataset
	raw, err := io.ReadAll(io.LimitReader(r, maxInputBytes+1))
	if err != nil {
		return data, fmt.Errorf("читання даних: %w", err)
	}
	if len(raw) > maxInputBytes {
		return data, errors.New("файл перевищує обмеження 1 МіБ")
	}

	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&data); err != nil {
		return data, fmt.Errorf("декодування JSON: %w", err)
	}

	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return data, errors.New("після JSON-документа знайдено зайві дані")
	}

	if err := validateSavedDataset(data); err != nil {
		return data, err
	}
	return data, nil
}

func loadDatasetFile(path string) (SavedDataset, error) {
	f, err := os.Open(path)
	if err != nil {
		return SavedDataset{}, fmt.Errorf("відкриття %q: %w", path, err)
	}
	data, readErr := loadDataset(f)
	if err := errors.Join(readErr, f.Close()); err != nil {
		return SavedDataset{}, err
	}
	return data, nil
}

func validateSavedDataset(data SavedDataset) error {
	if data.Variant != variantNum {
		return fmt.Errorf("чужий варіант: %d (очікується %d)", data.Variant, variantNum)
	}
	if strings.TrimSpace(data.Source) != "generator" {
		return fmt.Errorf("некоректне джерело даних: %q (очікується \"generator\")", data.Source)
	}

	switch data.SchemaVersion {
	case 1:
		if data.Unit != "thousands" && data.Unit != "persons" {
			return fmt.Errorf("некоректна одиниця вимірювання у схемі v1: %q", data.Unit)
		}
		if data.DisplayUnit != "" {
			return errors.New("поле displayUnit не допускається у схемі v1")
		}
	case 2:
		if data.Unit != "thousands" {
			return fmt.Errorf("у схемі v2 поле unit має дорівнювати \"thousands\" (отримано %q)", data.Unit)
		}
		if data.DisplayUnit != "thousands" && data.DisplayUnit != "persons" {
			return fmt.Errorf("некоректне поле displayUnit у схемі v2: %q (дозволено: thousands або persons)", data.DisplayUnit)
		}
	default:
		return fmt.Errorf("непідтримувана версія схеми: %d (очікується 1 або 2)", data.SchemaVersion)
	}

	if _, err := time.Parse(time.RFC3339, data.ObservedAt); err != nil {
		return fmt.Errorf("некоректний час observedAt (очікується RFC 3339): %w", err)
	}
	if _, err := analyzer.NewPopulationDataset(data.Subject, data.Values); err != nil {
		return err
	}
	return nil
}

func writeNewFile(path string, content []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fmt.Errorf("створення %q: %w", path, err)
	}
	n, writeErr := f.Write(content)
	if writeErr == nil && n != len(content) {
		writeErr = io.ErrShortWrite
	}
	if err := errors.Join(writeErr, f.Close()); err != nil {
		cleanupErr := os.Remove(path)
		return fmt.Errorf("запис %q: %w", path, errors.Join(err, cleanupErr))
	}
	return nil
}
