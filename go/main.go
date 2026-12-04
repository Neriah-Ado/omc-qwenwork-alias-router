package main

/*
#include <stdint.h>
#include <stdlib.h>

typedef struct {
	void* ptr;
	size_t len;
} cliproxy_buffer;

typedef struct {
	uint32_t abi_version;
	void* host_ctx;
	void* call;
	void* free_buffer;
} cliproxy_host_api;

typedef int (*plugin_call_fn)(char*, uint8_t*, size_t, cliproxy_buffer*);
typedef void (*plugin_free_fn)(void*, size_t);
typedef void (*plugin_shutdown_fn)(void);

typedef struct {
	uint32_t abi_version;
	plugin_call_fn call;
	plugin_free_fn free_buffer;
	plugin_shutdown_fn shutdown;
} cliproxy_plugin_api;

extern int cliproxyPluginCall(char*, uint8_t*, size_t, cliproxy_buffer*);
extern void cliproxyPluginFree(void*, size_t);
extern void cliproxyPluginShutdown(void);
*/
import "C"

import (
	"encoding/json"
	"errors"
	"unsafe"

	"github.com/router-for-me/CLIProxyAPI/v8/sdk/pluginabi"
)

func main() {}

//export cliproxy_plugin_init
func cliproxy_plugin_init(host *C.cliproxy_host_api, plugin *C.cliproxy_plugin_api) C.int {
	if host == nil || plugin == nil || uint32(host.abi_version) != pluginabi.ABIVersion {
		return 1
	}
	plugin.abi_version = C.uint32_t(pluginabi.ABIVersion)
	plugin.call = C.plugin_call_fn(C.cliproxyPluginCall)
	plugin.free_buffer = C.plugin_free_fn(C.cliproxyPluginFree)
	plugin.shutdown = C.plugin_shutdown_fn(C.cliproxyPluginShutdown)
	return 0
}

//export cliproxyPluginCall
func cliproxyPluginCall(method *C.char, request *C.uint8_t, requestLen C.size_t, response *C.cliproxy_buffer) (rc C.int) {
	if response == nil {
		return 1
	}
	response.ptr = nil
	response.len = 0
	defer func() {
		if recover() != nil {
			writeResponse(response, errorEnvelope("plugin_panic", "plugin call failed", 500))
			rc = 1
		}
	}()
	if method == nil || requestLen > 64<<20 {
		writeResponse(response, errorEnvelope("invalid_request", "invalid method or request size", 400))
		return 1
	}
	var input []byte
	if request != nil && requestLen > 0 {
		input = C.GoBytes(unsafe.Pointer(request), C.int(requestLen))
	}
	result, err := handleMethod(C.GoString(method), input)
	if err != nil {
		var pluginErr *pluginabi.Error
		if !errors.As(err, &pluginErr) {
			pluginErr = pluginabi.NewError("plugin_error", "plugin operation failed", 500)
		}
		writeResponse(response, marshalEnvelope(pluginabi.Envelope{OK: false, Error: pluginErr}))
		return 1
	}
	raw, err := json.Marshal(result)
	if err != nil {
		writeResponse(response, errorEnvelope("serialization_error", "could not encode result", 500))
		return 1
	}
	writeResponse(response, marshalEnvelope(pluginabi.Envelope{OK: true, Result: raw}))
	return 0
}

//export cliproxyPluginFree
func cliproxyPluginFree(ptr unsafe.Pointer, _ C.size_t) {
	if ptr != nil {
		C.free(ptr)
	}
}

//export cliproxyPluginShutdown
func cliproxyPluginShutdown() {}

func writeResponse(out *C.cliproxy_buffer, raw []byte) {
	if out == nil || len(raw) == 0 {
		return
	}
	out.ptr = C.CBytes(raw)
	out.len = C.size_t(len(raw))
}

func marshalEnvelope(value pluginabi.Envelope) []byte {
	raw, _ := json.Marshal(value)
	return raw
}

func errorEnvelope(code, message string, status int) []byte {
	return marshalEnvelope(pluginabi.Envelope{OK: false, Error: pluginabi.NewError(code, message, status)})
}
