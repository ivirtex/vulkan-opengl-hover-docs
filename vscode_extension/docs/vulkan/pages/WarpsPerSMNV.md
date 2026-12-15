[**WarpsPerSMNV**](https://docs.vulkan.org/refpages/latest/refpages/source/WarpsPerSMNV.html) — Number of warps per SM

## Description

`WarpsPerSMNV`

Decorating a variable with the `WarpsPerSMNV` built-in decoration will make that variable contain the maximum number of warps executing on an SM.

### Valid Usage

- The variable decorated with `WarpsPerSMNV` **must** be declared using the `Input` `Storage` `Class`
- The variable decorated with `WarpsPerSMNV` **must** be declared as a scalar 32-bit integer value
