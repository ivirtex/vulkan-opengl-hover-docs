[**vkGetDeviceProcAddr**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceProcAddr.html) — Return a function pointer for a command

In order to support systems with multiple Vulkan implementations, the function pointers returned by [vkGetInstanceProcAddr](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetInstanceProcAddr.html) **may** point to dispatch code that calls a different real implementation for different [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) objects or their child objects. The overhead of the internal dispatch for [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) objects can be avoided by obtaining device-specific function pointers for any commands that use a device or device-child object as their dispatchable object. Such function pointers **can** be obtained by calling:

```c
// Provided by VK_VERSION_1_0
PFN_vkVoidFunction vkGetDeviceProcAddr(
    VkDevice device,
    const char* pName);
```

## Description

The table below defines the various use cases for `vkGetDeviceProcAddr` and expected return value (“fp” is “function pointer”) for each case. A valid returned function pointer (“fp”) **must** not be `NULL`.

The returned function pointer is of type [PFN\_vkVoidFunction](https://docs.vulkan.org/refpages/latest/refpages/source/PFN_vkVoidFunction.html), and **must** be cast to the type of the command being queried before use. The function pointer **must** only be called with a dispatchable object (the first parameter) that is `device` or a child of `device`.

| `device` | `pName` | return value |
|---|---|---|
| `NULL` | \*1 | [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison) |
| invalid device | \*1 | [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison) |
| device | `NULL` | [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison) |
| device | requested core version2 device-level dispatchable command3 | fp4 |
| device | enabled extension device-level dispatchable command3 | fp4 |
| any other case, not covered above | | `NULL` |

Table 1. `vkGetDeviceProcAddr` behavior

1. "\*" means any representable value for the parameter (including valid values, invalid values, and `NULL`).
2. Device-level commands which are part of the core version specified by [VkApplicationInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkApplicationInfo.html)::`apiVersion` when creating the instance will always return a valid function pointer. If the [`maintenance5`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-maintenance5) feature is enabled, core commands beyond that version which are supported by the implementation will return `NULL`, otherwise the implementation **may** either return `NULL` or a function pointer. If a function pointer is returned, it **must** not be called.
3. In this function, device-level excludes all physical-device-level commands.
4. The returned function pointer **must** only be called with a dispatchable object (the first parameter) that is `device` or a child of `device` e.g. [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkQueue](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueue.html), or [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html).

## See Also

[PFN\_vkVoidFunction](https://docs.vulkan.org/refpages/latest/refpages/source/PFN_vkVoidFunction.html), [VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html)
