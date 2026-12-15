[**SMCountNV**](https://docs.vulkan.org/refpages/latest/refpages/source/SMCountNV.html) — Number of SMs on the device

## Description

`SMCountNV`

Decorating a variable with the `SMCountNV` built-in decoration will make that variable contain the number of SMs on the device.

### Valid Usage

- The variable decorated with `SMCountNV` **must** be declared using the `Input` `Storage` `Class`
- The variable decorated with `SMCountNV` **must** be declared as a scalar 32-bit integer value
