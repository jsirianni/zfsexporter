//go:build freebsd

package zfs

/*
#cgo LDFLAGS: -lzfs_core -lnvpair -luutil
#cgo CFLAGS: -DUNICODE
#include <libzfs_core.h>
#include <libnvpair.h>
#include <uutil.h>
#include <stdlib.h>
*/
import "C"

import (
	"context"
	"errors"
	"fmt"
	"unsafe"
)

type lzcAPI struct{}

func newLZCAPI() (API, error) {
	return &lzcAPI{}, nil
}

func (a *lzcAPI) ListDatasets(ctx context.Context) ([]string, error) {
	// Build input NVList with flags (recurse=true, include types=filesystems|snapshots|volumes)
	inputNvl := C.nvlist_alloc()
	if inputNvl == nil {
		return nil, errors.New("failed to allocate input nvlist")
	}
	defer C.nvlist_free(inputNvl)

	// Set recursive flag
	if C.nvlist_add_boolean_value(inputNvl, C.CString("recursive"), C.B_TRUE) != 0 {
		return nil, errors.New("failed to set recursive flag")
	}

	// Call the lzc enumeration function
	var outputNvl *C.nvlist_t
	ret := C.lzc_list(inputNvl, &outputNvl)
	if ret != 0 {
		return nil, fmt.Errorf("lzc_list failed with code %d", ret)
	}
	defer C.nvlist_free(outputNvl)

	// Check context cancellation
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}

	// Convert the returned NVList into []string
	var datasets []string
	var cookie *C.nvpair_t = nil

	for {
		cookie = C.nvlist_next_nvpair(outputNvl, cookie)
		if cookie == nil {
			break
		}

		name := C.nvpair_name(cookie)
		if name == nil {
			continue
		}

		datasets = append(datasets, C.GoString(name))

		// Check context cancellation during iteration
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
	}

	return datasets, nil
}

func (a *lzcAPI) GetDataset(ctx context.Context, name string) (*Dataset, error) {
	// Create an input NVList containing the dataset name and requested property keys
	inputNvl := C.nvlist_alloc()
	if inputNvl == nil {
		return nil, errors.New("failed to allocate input nvlist")
	}
	defer C.nvlist_free(inputNvl)

	// Add dataset name
	cName := C.CString(name)
	defer C.free(unsafe.Pointer(cName))

	if C.nvlist_add_string(inputNvl, C.CString("name"), cName) != 0 {
		return nil, errors.New("failed to add dataset name to nvlist")
	}

	// Request specific properties
	props := []string{"type", "used", "available", "referenced", "mountpoint", "logicalused", "compressratio"}
	for _, prop := range props {
		cProp := C.CString(prop)
		defer C.free(unsafe.Pointer(cProp))
		C.nvlist_add_boolean_value(inputNvl, cProp, C.B_TRUE)
	}

	// Invoke the lzc property getter
	var outputNvl *C.nvlist_t
	ret := C.lzc_get_props(inputNvl, &outputNvl)
	if ret != 0 {
		return nil, fmt.Errorf("lzc_get_props(%s) failed with code %d", name, ret)
	}
	defer C.nvlist_free(outputNvl)

	// Check context cancellation
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}

	// Convert the result NVList to Dataset fields & Properties
	dataset := &Dataset{
		Name:       name,
		Properties: nvlistToMap(outputNvl),
	}

	// Extract type from properties
	if datasetType, exists := dataset.Properties["type"]; exists {
		dataset.Type = datasetType
	}

	return dataset, nil
}

func (a *lzcAPI) GetAllDatasets(ctx context.Context) ([]Dataset, error) {
	// Get all dataset names first
	names, err := a.ListDatasets(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list datasets: %w", err)
	}

	// Check context cancellation
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}

	// Get properties for each dataset
	var datasets []Dataset
	for _, name := range names {
		dataset, err := a.GetDataset(ctx, name)
		if err != nil {
			// Log error but continue with other datasets
			continue
		}
		datasets = append(datasets, *dataset)

		// Check context cancellation during iteration
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
	}

	return datasets, nil
}
