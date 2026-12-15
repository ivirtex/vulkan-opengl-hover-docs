[**CoreCountARM**](https://docs.vulkan.org/refpages/latest/refpages/source/CoreCountARM.html) — Number of cores on the device

## Description

`CoreCountARM`

Decorating a variable with the `CoreCountARM` built-in decoration will make that variable contain the number of cores on the device.

### Valid Usage

- The variable decorated with `CoreCountARM` **must** be declared using the `Input` `Storage` `Class`
- The variable decorated with `CoreCountARM` **must** be declared as a scalar 32-bit integer value
