#!/usr/bin/env python3
"""Check the native ABI, alias catalog, router decision, and passive resources offline."""
import ctypes
import json
from argparse import ArgumentParser
from pathlib import Path

from release_metadata import PLUGIN_ID, read_metadata


class Buffer(ctypes.Structure):
    _fields_ = [("ptr", ctypes.c_void_p), ("len", ctypes.c_size_t)]


class HostAPI(ctypes.Structure):
    _fields_ = [("abi_version", ctypes.c_uint32), ("host_ctx", ctypes.c_void_p), ("call", ctypes.c_void_p), ("free_buffer", ctypes.c_void_p)]


class PluginAPI(ctypes.Structure):
    _fields_ = [("abi_version", ctypes.c_uint32), ("call", ctypes.c_void_p), ("free_buffer", ctypes.c_void_p), ("shutdown", ctypes.c_void_p)]


def field(obj, name, default=None):
    normalized = name.replace("_", "").replace("-", "").lower()
    for key, value in obj.items():
        if key.replace("_", "").replace("-", "").lower() == normalized:
            return value
    return default


def smoke(library, version):
    native = ctypes.CDLL(str(library.resolve()))
    native.cliproxy_plugin_init.argtypes = [ctypes.POINTER(HostAPI), ctypes.POINTER(PluginAPI)]
    native.cliproxy_plugin_init.restype = ctypes.c_int
    host = HostAPI(abi_version=1)
    plugin = PluginAPI()
    if native.cliproxy_plugin_init(ctypes.byref(host), ctypes.byref(plugin)) != 0 or plugin.abi_version != 1:
        raise ValueError("native plugin initialization failed")
    call = ctypes.CFUNCTYPE(ctypes.c_int, ctypes.c_char_p, ctypes.c_void_p, ctypes.c_size_t, ctypes.POINTER(Buffer))(plugin.call)
    free = ctypes.CFUNCTYPE(None, ctypes.c_void_p, ctypes.c_size_t)(plugin.free_buffer)
    shutdown = ctypes.CFUNCTYPE(None)(plugin.shutdown)

    def rpc_raw(method, request):
        raw = json.dumps(request).encode("utf-8")
        source = ctypes.create_string_buffer(raw)
        response = Buffer()
        rc = call(method.encode("ascii"), source, len(raw), ctypes.byref(response))
        try:
            envelope = json.loads(ctypes.string_at(response.ptr, response.len))
        finally:
            free(response.ptr, response.len)
        return rc, envelope

    def rpc(method, request):
        rc, envelope = rpc_raw(method, request)
        if rc != 0 or envelope.get("ok") is not True:
            raise ValueError(f"native {method} failed")
        return envelope["result"]

    try:
        registration = rpc("plugin.register", {})
        if registration["metadata"]["Name"] != "OMC QwenWork Alias Router" or registration["metadata"]["Version"] != version:
            raise ValueError("native registration metadata differs from release")
        caps = registration["capabilities"]
        if not all(caps.get(name) for name in ("model_provider", "model_router", "executor", "management_api")):
            raise ValueError("native registration is missing required capabilities")
        models = field(rpc("model.static", {}), "models", [])
        if len(models) != 14 or field(models[0], "id") != "qwenwork--flash":
            raise ValueError("native alias catalog is incomplete")
        route = rpc("model.route", {"RequestedModel": "qwenwork--flash"})
        if not field(route, "handled") or field(route, "target_kind") != "provider" or field(route, "target") != "qwenwork" or field(route, "target_model") != "qwenwork/flash":
            raise ValueError("native alias route is incorrect")
        rc, envelope = rpc_raw("executor.count_tokens", {})
        error = envelope.get("error", {})
        if rc == 0 or envelope.get("ok") is not False or field(error, "code") != "executor_unavailable" or field(error, "http_status") != 502:
            raise ValueError("native executor fail-fast behavior is incorrect")
        resources = field(rpc("management.register", {}), "resources", [])
        if [field(item, "path") for item in resources] != ["/logo.png", "/omc.json"]:
            raise ValueError("native passive resource list is incorrect")
        prefix = f"/v0/resource/plugins/{PLUGIN_ID}/"
        logo = rpc("management.handle", {"Method": "GET", "Path": prefix + "logo.png"})
        descriptor = rpc("management.handle", {"Method": "GET", "Path": prefix + "omc.json"})
        if field(logo, "status_code") != 200 or field(descriptor, "status_code") != 200:
            raise ValueError("native passive resources are unavailable")
        denied = rpc("management.handle", {"Method": "POST", "Path": prefix + "omc.json"})
        if field(denied, "status_code") != 405:
            raise ValueError("native passive resources accepted a non-GET request")
        print(f"native ABI verified: {library.name}, version={version}, aliases={len(models)}")
    finally:
        shutdown()


def main():
    parser = ArgumentParser(description=__doc__)
    parser.add_argument("--library", required=True, type=Path)
    parser.add_argument("--version", required=True)
    args = parser.parse_args()
    version, _ = read_metadata(version=args.version)
    smoke(args.library, version)


if __name__ == "__main__":
    main()
