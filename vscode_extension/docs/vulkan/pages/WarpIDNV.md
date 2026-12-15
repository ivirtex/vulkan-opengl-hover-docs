[**WarpIDNV**](https://docs.vulkan.org/refpages/latest/refpages/source/WarpIDNV.html) — Warp ID within an SM of a shader invocation

## Description

`WarpIDNV`

Decorating a variable with the `WarpIDNV` built-in decoration will make that variable contain the ID of the warp on an SM on which the current shader invocation is running. This variable is in the range \[0, `WarpsPerSMNV`-1].

### Valid Usage

- The variable decorated with `WarpIDNV` **must** be declared using the `Input` `Storage` `Class`
- The variable decorated with `WarpIDNV` **must** be declared as a scalar 32-bit integer value
