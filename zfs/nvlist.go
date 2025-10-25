//go:build freebsd

package zfs

/*
#include <libnvpair.h>
#include <stdlib.h>
*/
import "C"
import (
	"fmt"
	"strconv"
	"unsafe"
)

func nvlistToMap(nvl *C.nvlist_t) map[string]string {
	out := make(map[string]string)
	if nvl == nil {
		return out
	}

	var cookie *C.nvpair_t = nil
	
	for {
		cookie = C.nvlist_next_nvpair(nvl, cookie)
		if cookie == nil {
			break
		}
		
		name := C.nvpair_name(cookie)
		if name == nil {
			continue
		}
		
		nameStr := C.GoString(name)
		dataType := C.nvpair_type(cookie)
		
		switch dataType {
		case C.DATA_TYPE_STRING:
			var value *C.char
			if C.nvpair_value_string(cookie, &value) == 0 && value != nil {
				out[nameStr] = C.GoString(value)
			}
			
		case C.DATA_TYPE_UINT64:
			var value C.uint64_t
			if C.nvpair_value_uint64(cookie, &value) == 0 {
				out[nameStr] = strconv.FormatUint(uint64(value), 10)
			}
			
		case C.DATA_TYPE_INT64:
			var value C.int64_t
			if C.nvpair_value_int64(cookie, &value) == 0 {
				out[nameStr] = strconv.FormatInt(int64(value), 10)
			}
			
		case C.DATA_TYPE_BOOLEAN_VALUE:
			var value C.boolean_t
			if C.nvpair_value_boolean_value(cookie, &value) == 0 {
				if value == C.B_TRUE {
					out[nameStr] = "true"
				} else {
					out[nameStr] = "false"
				}
			}
			
		case C.DATA_TYPE_STRING_ARRAY:
			var value **C.char
			var count C.uint_t
			if C.nvpair_value_string_array(cookie, &value, &count) == 0 && value != nil {
				// Convert string array to comma-separated string
				var strArray []string
				for i := C.uint_t(0); i < count; i++ {
					if C.goStringArrayGet(value, i) != nil {
						strArray = append(strArray, C.GoString(C.goStringArrayGet(value, i)))
					}
				}
				// For now, just take the first element or join them
				if len(strArray) > 0 {
					out[nameStr] = strArray[0]
				}
			}
			
		case C.DATA_TYPE_NVLIST:
			// For nested nvlists, we'll skip them for now to keep the API simple
			// In a full implementation, you might want to flatten them or handle them specially
			continue
			
		default:
			// For unsupported types, convert to string representation
			out[nameStr] = fmt.Sprintf("unsupported_type_%d", dataType)
		}
	}
	
	return out
}

// Helper function to access string array elements safely
// This is a workaround since C doesn't have direct array access
func C.goStringArrayGet(arr **C.char, index C.uint_t) *C.char {
	if arr == nil {
		return nil
	}
	// Cast to uintptr, add offset, then cast back
	ptr := uintptr(unsafe.Pointer(arr)) + uintptr(index)*unsafe.Sizeof(*arr)
	return *(**C.char)(unsafe.Pointer(ptr))
}
